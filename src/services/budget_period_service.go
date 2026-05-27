package services

import (
	"fmt"

	"pacing-service/src/dto"
	"pacing-service/src/models"
	"pacing-service/src/repositories"
)

type BudgetPeriodService struct {
	periodRepo   *repositories.BudgetPeriodRepository
	campaignRepo *repositories.CampaignRepository
}

func NewBudgetPeriodService(periodRepo *repositories.BudgetPeriodRepository, campaignRepo *repositories.CampaignRepository) *BudgetPeriodService {
	return &BudgetPeriodService{
		periodRepo:   periodRepo,
		campaignRepo: campaignRepo,
	}
}

func (s *BudgetPeriodService) CreatePeriod(dto *dto.BudgetPeriodCreateDTO) (*models.BudgetPeriod, error) {
	campaign, err := s.campaignRepo.GetByID(dto.CampaignID)
	if err != nil {
		return nil, err
	}
	if campaign == nil {
		return nil, fmt.Errorf("campaign not found")
	}

	if dto.PeriodEnd.Before(dto.PeriodStart) {
		return nil, fmt.Errorf("period end must be after period start")
	}

	period := &models.BudgetPeriod{
		CampaignID:  dto.CampaignID,
		PeriodStart: dto.PeriodStart,
		PeriodEnd:   dto.PeriodEnd,
		DailyBudget: dto.DailyBudget,
		TotalBudget: dto.TotalBudget,
	}

	id, err := s.periodRepo.Create(period)
	if err != nil {
		return nil, err
	}

	period.ID = id
	return period, nil
}

func (s *BudgetPeriodService) GetPeriod(id int64) (*models.BudgetPeriod, error) {
	period, err := s.periodRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if period == nil {
		return nil, fmt.Errorf("budget period not found")
	}
	return period, nil
}

func (s *BudgetPeriodService) GetPeriodsByCampaign(campaignID int64) ([]*models.BudgetPeriod, error) {
	return s.periodRepo.GetByCampaignID(campaignID)
}

func (s *BudgetPeriodService) GetCurrentPeriod(campaignID int64) (*models.BudgetPeriod, error) {
	return s.periodRepo.GetCurrentPeriod(campaignID)
}

func (s *BudgetPeriodService) UpdatePeriod(id int64, dto *dto.BudgetPeriodCreateDTO) (*models.BudgetPeriod, error) {
	period, err := s.periodRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if period == nil {
		return nil, fmt.Errorf("budget period not found")
	}

	period.PeriodStart = dto.PeriodStart
	period.PeriodEnd = dto.PeriodEnd
	period.DailyBudget = dto.DailyBudget
	period.TotalBudget = dto.TotalBudget

	if err := s.periodRepo.Update(period); err != nil {
		return nil, err
	}

	return period, nil
}

func (s *BudgetPeriodService) DeletePeriod(id int64) error {
	period, err := s.periodRepo.GetByID(id)
	if err != nil {
		return err
	}
	if period == nil {
		return fmt.Errorf("budget period not found")
	}

	return s.periodRepo.Delete(id)
}
