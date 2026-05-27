package services

import (
	"fmt"
	"time"

	"pacing-service/src/dto"
	"pacing-service/src/models"
	"pacing-service/src/repositories"
)

type CampaignService struct {
	campaignRepo *repositories.CampaignRepository
}

func NewCampaignService(campaignRepo *repositories.CampaignRepository) *CampaignService {
	return &CampaignService{campaignRepo: campaignRepo}
}

func (s *CampaignService) CreateCampaign(dto *dto.CampaignCreateDTO) (*models.Campaign, error) {
	if dto.EndDate.Before(dto.StartDate) {
		return nil, fmt.Errorf("end date must be after start date")
	}

	campaign := &models.Campaign{
		Name:      dto.Name,
		Budget:    dto.Budget,
		TargetCPA: dto.TargetCPA,
		Status:    dto.Status,
		StartDate: dto.StartDate,
		EndDate:   dto.EndDate,
	}

	id, err := s.campaignRepo.Create(campaign)
	if err != nil {
		return nil, err
	}

	campaign.ID = id
	return campaign, nil
}

func (s *CampaignService) GetCampaign(id int64) (*models.Campaign, error) {
	campaign, err := s.campaignRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if campaign == nil {
		return nil, fmt.Errorf("campaign not found")
	}
	return campaign, nil
}

func (s *CampaignService) GetAllCampaigns() ([]*models.Campaign, error) {
	return s.campaignRepo.GetAll()
}

func (s *CampaignService) UpdateCampaign(id int64, dto *dto.CampaignUpdateDTO) (*models.Campaign, error) {
	campaign, err := s.campaignRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if campaign == nil {
		return nil, fmt.Errorf("campaign not found")
	}

	if dto.Name != "" {
		campaign.Name = dto.Name
	}
	if dto.Budget > 0 {
		campaign.Budget = dto.Budget
	}
	if dto.TargetCPA > 0 {
		campaign.TargetCPA = dto.TargetCPA
	}
	if dto.Status != "" {
		campaign.Status = dto.Status
	}
	if !dto.StartDate.IsZero() {
		campaign.StartDate = dto.StartDate
	}
	if !dto.EndDate.IsZero() {
		campaign.EndDate = dto.EndDate
	}

	if campaign.EndDate.Before(campaign.StartDate) {
		return nil, fmt.Errorf("end date must be after start date")
	}

	if err := s.campaignRepo.Update(campaign); err != nil {
		return nil, err
	}

	return campaign, nil
}

func (s *CampaignService) DeleteCampaign(id int64) error {
	campaign, err := s.campaignRepo.GetByID(id)
	if err != nil {
		return err
	}
	if campaign == nil {
		return fmt.Errorf("campaign not found")
	}

	return s.campaignRepo.Delete(id)
}

func (s *CampaignService) GetCampaignStatus(id int64) (string, error) {
	campaign, err := s.campaignRepo.GetByID(id)
	if err != nil {
		return "", err
	}
	if campaign == nil {
		return "", fmt.Errorf("campaign not found")
	}
	return campaign.Status, nil
}
