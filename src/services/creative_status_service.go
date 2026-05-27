package services

import (
	"fmt"

	"pacing-service/src/dto"
	"pacing-service/src/models"
	"pacing-service/src/repositories"
)

type CreativeStatusService struct {
	creativeRepo *repositories.CreativeStatusRepository
	campaignRepo *repositories.CampaignRepository
}

func NewCreativeStatusService(creativeRepo *repositories.CreativeStatusRepository, campaignRepo *repositories.CampaignRepository) *CreativeStatusService {
	return &CreativeStatusService{
		creativeRepo: creativeRepo,
		campaignRepo: campaignRepo,
	}
}

func (s *CreativeStatusService) CreateCreativeStatus(dto *dto.CreativeStatusDTO) (*models.CreativeStatus, error) {
	campaign, err := s.campaignRepo.GetByID(dto.CampaignID)
	if err != nil {
		return nil, err
	}
	if campaign == nil {
		return nil, fmt.Errorf("campaign not found")
	}

	status := &models.CreativeStatus{
		CampaignID:  dto.CampaignID,
		CreativeID:   dto.CreativeID,
		Status:      dto.Status,
		Impressions: dto.Impressions,
		Clicks:      dto.Clicks,
	}

	id, err := s.creativeRepo.Create(status)
	if err != nil {
		return nil, err
	}

	status.ID = id
	return status, nil
}

func (s *CreativeStatusService) GetCreativeStatus(id int64) (*models.CreativeStatus, error) {
	status, err := s.creativeRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if status == nil {
		return nil, fmt.Errorf("creative status not found")
	}
	return status, nil
}

func (s *CreativeStatusService) GetCreativeStatusesByCampaign(campaignID int64) ([]*models.CreativeStatus, error) {
	return s.creativeRepo.GetByCampaignID(campaignID)
}

func (s *CreativeStatusService) GetActiveCreatives(campaignID int64) ([]*models.CreativeStatus, error) {
	return s.creativeRepo.GetActiveByCampaignID(campaignID)
}

func (s *CreativeStatusService) GetCreativeCount(campaignID int64) (total int, active int, err error) {
	return s.creativeRepo.CountByCampaignID(campaignID)
}

func (s *CreativeStatusService) UpdateCreativeStatus(id int64, dto *dto.CreativeStatusDTO) (*models.CreativeStatus, error) {
	status, err := s.creativeRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if status == nil {
		return nil, fmt.Errorf("creative status not found")
	}

	status.Status = dto.Status
	status.Impressions = dto.Impressions
	status.Clicks = dto.Clicks

	if err := s.creativeRepo.Update(status); err != nil {
		return nil, err
	}

	return status, nil
}

func (s *CreativeStatusService) DeleteCreativeStatus(id int64) error {
	status, err := s.creativeRepo.GetByID(id)
	if err != nil {
		return err
	}
	if status == nil {
		return fmt.Errorf("creative status not found")
	}

	return s.creativeRepo.Delete(id)
}

func (s *CreativeStatusService) HasSufficientCreatives(campaignID int64, minRequired int) (bool, error) {
	_, active, err := s.creativeRepo.CountByCampaignID(campaignID)
	if err != nil {
		return false, err
	}
	return active >= minRequired, nil
}
