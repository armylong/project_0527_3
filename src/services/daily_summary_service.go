package services

import (
	"fmt"
	"strings"
	"time"

	"pacing-service/src/dto"
	"pacing-service/src/models"
	"pacing-service/src/repositories"
	"pacing-service/src/utils"
)

type DailySummaryService struct {
	campaignRepo   *repositories.CampaignRepository
	spendRepo      *repositories.SpendRecordRepository
	conversionRepo *repositories.ConversionRecordRepository
	summaryRepo    *repositories.DailySummaryRepository
	pacingService  *PacingService
}

func NewDailySummaryService(
	campaignRepo *repositories.CampaignRepository,
	spendRepo *repositories.SpendRecordRepository,
	conversionRepo *repositories.ConversionRecordRepository,
	summaryRepo *repositories.DailySummaryRepository,
	pacingService *PacingService,
) *DailySummaryService {
	return &DailySummaryService{
		campaignRepo:   campaignRepo,
		spendRepo:      spendRepo,
		conversionRepo: conversionRepo,
		summaryRepo:    summaryRepo,
		pacingService:  pacingService,
	}
}

func (s *DailySummaryService) GenerateDailySummary(campaignID int64, date time.Time) (*models.DailySummary, error) {
	campaign, err := s.campaignRepo.GetByID(campaignID)
	if err != nil {
		return nil, err
	}
	if campaign == nil {
		return nil, fmt.Errorf("campaign not found")
	}

	dateStr := date.Format("2006-01-02")
	startStr := dateStr + " 00:00:00"
	endStr := dateStr + " 23:59:59"

	totalSpend, err := s.spendRepo.GetSpendByDateRange(campaignID, startStr, endStr)
	if err != nil {
		return nil, err
	}

	totalConversions, err := s.conversionRepo.GetConversionsByDateRange(campaignID, startStr, endStr)
	if err != nil {
		return nil, err
	}

	avgCPA := utils.CalculateCPA(totalSpend, totalConversions)
	budgetProgress := utils.CalculateBudgetProgress(totalSpend, campaign.Budget)
	timeProgress := utils.CalculateTimeProgress(campaign.StartDate, campaign.EndDate)

	evalResult, err := s.pacingService.EvaluatePacing(campaignID)
	if err != nil {
		return nil, err
	}

	summary := &models.DailySummary{
		CampaignID:       campaignID,
		Date:             date,
		TotalSpend:       totalSpend,
		TotalConversions: totalConversions,
		AvgCPA:          avgCPA,
		BudgetUsedPct:   budgetProgress,
		TimeProgress:     timeProgress,
		Recommendation:   evalResult.Recommendation,
	}

	if err := s.summaryRepo.Upsert(summary); err != nil {
		return nil, err
	}

	return summary, nil
}

func (s *DailySummaryService) GetSummary(id int64) (*models.DailySummary, error) {
	summary, err := s.summaryRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if summary == nil {
		return nil, fmt.Errorf("daily summary not found")
	}
	return summary, nil
}

func (s *DailySummaryService) GetSummariesByCampaign(campaignID int64, limit int) ([]*models.DailySummary, error) {
	if limit <= 0 {
		limit = 30
	}
	return s.summaryRepo.GetByCampaignID(campaignID, limit)
}

func (s *DailySummaryService) GetSummariesByDateRange(query *dto.DailySummaryQueryDTO) ([]*models.DailySummary, error) {
	if query.CampaignID <= 0 {
		return nil, fmt.Errorf("campaign_id is required")
	}

	startDate := query.StartDate
	endDate := query.EndDate

	if startDate == "" {
		startDate = time.Now().AddDate(0, 0, -30).Format("2006-01-02")
	}
	if endDate == "" {
		endDate = time.Now().Format("2006-01-02")
	}

	startStr := startDate + " 00:00:00"
	endStr := endDate + " 23:59:59"

	return s.summaryRepo.GetByDateRange(query.CampaignID, startStr, endStr)
}

func (s *DailySummaryService) GetLatestSummary(campaignID int64) (*models.DailySummary, error) {
	return s.summaryRepo.GetLatestByCampaignID(campaignID)
}

func (s *DailySummaryService) GenerateAllDailySummaries(date time.Time) (int, error) {
	campaigns, err := s.campaignRepo.GetAll()
	if err != nil {
		return 0, err
	}

	count := 0
	for _, campaign := range campaigns {
		_, err := s.GenerateDailySummary(campaign.ID, date)
		if err != nil {
			continue
		}
		count++
	}

	return count, nil
}

func (s *DailySummaryService) CleanupOldSummaries(days int) error {
	if days <= 0 {
		days = 90
	}
	return s.summaryRepo.DeleteOlderThan(days)
}

func (s *DailySummaryService) GetDailySummaryReport(campaignID int64) (*map[string]interface{}, error) {
	campaign, err := s.campaignRepo.GetByID(campaignID)
	if err != nil {
		return nil, err
	}
	if campaign == nil {
		return nil, fmt.Errorf("campaign not found")
	}

	summaries, err := s.summaryRepo.GetByCampaignID(campaignID, 30)
	if err != nil {
		return nil, err
	}

	totalSpend := 0.0
	totalConversions := int64(0)
	for _, summary := range summaries {
		totalSpend += summary.TotalSpend
		totalConversions += summary.TotalConversions
	}

	avgCPA := utils.CalculateCPA(totalSpend, totalConversions)

	report := map[string]interface{}{
		"campaign_id":       campaignID,
		"campaign_name":     campaign.Name,
		"total_spend":       totalSpend,
		"total_budget":      campaign.Budget,
		"budget_used_pct":   utils.CalculateBudgetProgress(totalSpend, campaign.Budget),
		"total_conversions": totalConversions,
		"avg_cpa":           avgCPA,
		"target_cpa":        campaign.TargetCPA,
		"remaining_days":    utils.CalculateRemainingDays(campaign.EndDate),
		"summaries_count":   len(summaries),
	}

	if len(summaries) > 0 {
		var recommendations []string
		for _, sum := range summaries {
			if sum.Recommendation != "" {
				recommendations = append(recommendations, sum.Recommendation)
			}
		}
		if len(recommendations) > 0 {
			report["recent_recommendations"] = strings.Join(recommendations, ", ")
		}
	}

	return &report, nil
}
