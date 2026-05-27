package services

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"pacing-service/src/dto"
	"pacing-service/src/models"
	"pacing-service/src/repositories"
	"pacing-service/src/utils"
)

type PacingService struct {
	campaignRepo     *repositories.CampaignRepository
	spendRepo        *repositories.SpendRecordRepository
	conversionRepo   *repositories.ConversionRecordRepository
	creativeRepo     *repositories.CreativeStatusRepository
	ruleRepo         *repositories.PacingRuleRepository
	recommendationRepo *repositories.PacingRecommendationRepository
	dailySummaryRepo *repositories.DailySummaryRepository
}

func NewPacingService(
	campaignRepo *repositories.CampaignRepository,
	spendRepo *repositories.SpendRecordRepository,
	conversionRepo *repositories.ConversionRecordRepository,
	creativeRepo *repositories.CreativeStatusRepository,
	ruleRepo *repositories.PacingRuleRepository,
	recommendationRepo *repositories.PacingRecommendationRepository,
	dailySummaryRepo *repositories.DailySummaryRepository,
) *PacingService {
	return &PacingService{
		campaignRepo:       campaignRepo,
		spendRepo:           spendRepo,
		conversionRepo:      conversionRepo,
		creativeRepo:        creativeRepo,
		ruleRepo:            ruleRepo,
		recommendationRepo: recommendationRepo,
		dailySummaryRepo:   dailySummaryRepo,
	}
}

func (s *PacingService) EvaluatePacing(campaignID int64) (*dto.PacingEvaluateResponseDTO, error) {
	campaign, err := s.campaignRepo.GetByID(campaignID)
	if err != nil {
		return nil, err
	}
	if campaign == nil {
		return nil, fmt.Errorf("campaign not found")
	}

	totalSpend, err := s.spendRepo.GetTotalSpendByCampaignID(campaignID)
	if err != nil {
		return nil, err
	}

	totalConversions, err := s.conversionRepo.GetTotalConversionsByCampaignID(campaignID)
	if err != nil {
		return nil, err
	}

	creativeCount, activeCreatives, err := s.creativeRepo.CountByCampaignID(campaignID)
	if err != nil {
		return nil, err
	}

	budgetProgress := utils.CalculateBudgetProgress(totalSpend, campaign.Budget)
	timeProgress := utils.CalculateTimeProgress(campaign.StartDate, campaign.EndDate)
	remainingDays := utils.CalculateRemainingDays(campaign.EndDate)
	totalDays := utils.GetPeriodDays(campaign.StartDate, campaign.EndDate)
	currentCPA := utils.CalculateCPA(totalSpend, totalConversions)
	deviationWeight := utils.CalculateDeviationWeight(remainingDays, totalDays)

	reasons := []string{}
	action := "MAINTAIN"
	confidence := 0.5

	budgetDeviation := budgetProgress - timeProgress
	if math.Abs(budgetDeviation) > 10 {
		deviationWeight = math.Min(deviationWeight*1.5, 2.0)
	}

	if utils.IsOverspend(budgetProgress, timeProgress) {
		overspendPct := budgetProgress - timeProgress
		if overspendPct > 20*deviationWeight {
			action = "DECELERATE"
			confidence = math.Min(0.9, 0.6+overspendPct/100)
			reasons = append(reasons, fmt.Sprintf("预算消耗进度(%.1f%%)高于时间进度(%.1f%%) %.1f%%,建议降速", budgetProgress, timeProgress, overspendPct))
		} else if overspendPct > 10 {
			action = "MAINTAIN"
			confidence = 0.5
			reasons = append(reasons, fmt.Sprintf("预算消耗略快于时间进度(%.1f%%)", overspendPct))
		}
	} else if utils.IsUnderspend(budgetProgress, timeProgress) {
		underspendPct := timeProgress - budgetProgress
		if underspendPct > 20*deviationWeight {
			action = "ACCELERATE"
			confidence = math.Min(0.9, 0.6+underspendPct/100)
			reasons = append(reasons, fmt.Sprintf("预算消耗进度(%.1f%%)落后于时间进度(%.1f%%) %.1f%%,建议加速", budgetProgress, timeProgress, underspendPct))
		}
	}

	if utils.IsCPAExceeded(currentCPA, campaign.TargetCPA) && campaign.TargetCPA > 0 {
		cpaOverrunPct := (currentCPA - campaign.TargetCPA) / campaign.TargetCPA * 100
		if cpaOverrunPct > 30 {
			if action == "ACCELERATE" {
				action = "MAINTAIN"
				confidence = 0.4
				reasons = append(reasons, fmt.Sprintf("CPA超标(%.2f > %.2f,超出%.1f%%),不建议加速", currentCPA, campaign.TargetCPA, cpaOverrunPct))
			} else if action == "MAINTAIN" {
				action = "DECELERATE"
				confidence = math.Min(0.85, 0.5+cpaOverrunPct/100)
				reasons = append(reasons, fmt.Sprintf("CPA超标(%.2f > %.2f,超出%.1f%%),建议降速", currentCPA, campaign.TargetCPA, cpaOverrunPct))
			}
		}
	}

	if totalConversions < 5 && remainingDays < 7 {
		reasons = append(reasons, fmt.Sprintf("转化数量不足(%d),周期即将结束,建议暂停", totalConversions))
		action = "PAUSE"
		confidence = 0.8
	}

	if activeCreatives < 2 {
		if action == "ACCELERATE" {
			action = "MAINTAIN"
			confidence = 0.3
			reasons = append(reasons, fmt.Sprintf("活跃素材不足(%d个),不建议加速", activeCreatives))
		}
	}

	if utils.IsNearPeriodEnd(remainingDays, totalDays) && remainingDays > 0 {
		remainingBudget := campaign.Budget - totalSpend
		if remainingBudget > 0 && remainingBudget/campaign.Budget > 0.2 {
			reasons = append(reasons, fmt.Sprintf("接近周期末(剩余%d天),剩余预算%.2f占%.1f%%", remainingDays, remainingBudget, remainingBudget/campaign.Budget*100))
			if action != "PAUSE" {
				action = "DECELERATE"
				confidence = math.Min(0.75, confidence+0.2)
			}
		}
	}

	if action == "PAUSE" && campaign.Status == "completed" {
		action = "MAINTAIN"
		reasons = []string{"计划已结束,维持现状"}
		confidence = 1.0
	}

	recommendationText := s.getRecommendationText(action)

	response := &dto.PacingEvaluateResponseDTO{
		CampaignID:       campaignID,
		Recommendation:   recommendationText,
		Action:           action,
		Confidence:       math.Round(confidence*100) / 100,
		BudgetProgress:   budgetProgress,
		TimeProgress:     timeProgress,
		CurrentCPA:       currentCPA,
		TargetCPA:        campaign.TargetCPA,
		TotalSpend:       totalSpend,
		TotalBudget:      campaign.Budget,
		TotalConversions: totalConversions,
		RemainingDays:    remainingDays,
		CreativeCount:    creativeCount,
		ActiveCreatives:  activeCreatives,
		Reasons:          reasons,
	}

	rec := &models.PacingRecommendation{
		CampaignID:     campaignID,
		Recommendation: recommendationText,
		Action:          action,
		Confidence:     confidence,
		Reasons:         strings.Join(reasons, "; "),
		CalculatedAt:   time.Now(),
	}
	s.recommendationRepo.Create(rec)

	return response, nil
}

func (s *PacingService) GetRecommendations(campaignID int64, limit int) ([]*models.PacingRecommendation, error) {
	if limit <= 0 {
		limit = 10
	}
	return s.recommendationRepo.GetByCampaignID(campaignID, limit)
}

func (s *PacingService) GetLatestRecommendation(campaignID int64) (*models.PacingRecommendation, error) {
	return s.recommendationRepo.GetLatestByCampaignID(campaignID)
}

func (s *PacingService) GetAllRules() ([]*models.PacingRule, error) {
	return s.ruleRepo.GetAll()
}

func (s *PacingService) CreateRule(rule *models.PacingRule) (int64, error) {
	return s.ruleRepo.Create(rule)
}

func (s *PacingService) UpdateRule(rule *models.PacingRule) error {
	return s.ruleRepo.Update(rule)
}

func (s *PacingService) DeleteRule(id int64) error {
	return s.ruleRepo.Delete(id)
}

func (s *PacingService) getRecommendationText(action string) string {
	switch action {
	case "PAUSE":
		return "建议暂停投放"
	case "ACCELERATE":
		return "建议加速消耗"
	case "DECELERATE":
		return "建议降速消耗"
	case "MAINTAIN":
		return "建议维持当前节奏"
	default:
		return "暂无建议"
	}
}

type ruleResult struct {
	action    string
	confidence float64
	reason    string
	weight    float64
}

func (s *PacingService) evaluateRules(campaignID int64, budgetProgress, timeProgress, currentCPA, targetCPA float64) []ruleResult {
	rules, err := s.ruleRepo.GetActiveRules()
	if err != nil {
		return nil
	}

	var results []ruleResult
	for _, rule := range rules {
		result := s.evaluateSingleRule(rule, budgetProgress, timeProgress, currentCPA, targetCPA)
		if result != nil {
			results = append(results, *result)
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].weight > results[j].weight
	})

	return results
}

func (s *PacingService) evaluateSingleRule(rule *models.PacingRule, budgetProgress, timeProgress, currentCPA, targetCPA float64) *ruleResult {
	var matches bool
	var value float64

	switch rule.Condition {
	case "overspend":
		value = budgetProgress - timeProgress
		matches = value > rule.Threshold
	case "underspend":
		value = timeProgress - budgetProgress
		matches = value > rule.Threshold
	case "cpa_exceeded":
		if targetCPA > 0 {
			value = (currentCPA - targetCPA) / targetCPA * 100
			matches = value > rule.Threshold
		}
	case "low_conversions":
		matches = int64(rule.Threshold) == 0
	}

	if matches {
		return &ruleResult{
			action:     rule.Action,
			confidence: 0.5 * rule.Weight,
			reason:     fmt.Sprintf("规则[%s]触发: %s", rule.Name, rule.Condition),
			weight:     rule.Weight,
		}
	}

	return nil
}
