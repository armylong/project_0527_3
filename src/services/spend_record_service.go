package services

import (
	"fmt"

	"pacing-service/src/dto"
	"pacing-service/src/models"
	"pacing-service/src/repositories"
)

type SpendRecordService struct {
	spendRepo    *repositories.SpendRecordRepository
	campaignRepo *repositories.CampaignRepository
}

func NewSpendRecordService(spendRepo *repositories.SpendRecordRepository, campaignRepo *repositories.CampaignRepository) *SpendRecordService {
	return &SpendRecordService{
		spendRepo:    spendRepo,
		campaignRepo: campaignRepo,
	}
}

func (s *SpendRecordService) ImportSpendRecord(dto *dto.SpendRecordCreateDTO) (*models.SpendRecord, error) {
	campaign, err := s.campaignRepo.GetByID(dto.CampaignID)
	if err != nil {
		return nil, err
	}
	if campaign == nil {
		return nil, fmt.Errorf("campaign not found")
	}

	record := &models.SpendRecord{
		CampaignID:  dto.CampaignID,
		Date:        dto.Date,
		Amount:      dto.Amount,
		Description: dto.Description,
	}

	id, err := s.spendRepo.Create(record)
	if err != nil {
		return nil, err
	}

	record.ID = id
	return record, nil
}

func (s *SpendRecordService) ImportSpendRecordsBatch(dto *dto.SpendRecordBatchDTO) (int, error) {
	campaign, err := s.campaignRepo.GetByID(dto.Records[0].CampaignID)
	if err != nil {
		return 0, err
	}
	if campaign == nil {
		return 0, fmt.Errorf("campaign not found")
	}

	var records []models.SpendRecord
	for _, r := range dto.Records {
		records = append(records, models.SpendRecord{
			CampaignID:  r.CampaignID,
			Date:        r.Date,
			Amount:      r.Amount,
			Description: r.Description,
		})
	}

	if err := s.spendRepo.CreateBatch(records); err != nil {
		return 0, err
	}

	return len(records), nil
}

func (s *SpendRecordService) GetSpendRecord(id int64) (*models.SpendRecord, error) {
	record, err := s.spendRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if record == nil {
		return nil, fmt.Errorf("spend record not found")
	}
	return record, nil
}

func (s *SpendRecordService) GetSpendRecordsByCampaign(campaignID int64) ([]*models.SpendRecord, error) {
	return s.spendRepo.GetByCampaignID(campaignID)
}

func (s *SpendRecordService) GetTotalSpend(campaignID int64) (float64, error) {
	return s.spendRepo.GetTotalSpendByCampaignID(campaignID)
}

func (s *SpendRecordService) DeleteSpendRecord(id int64) error {
	record, err := s.spendRepo.GetByID(id)
	if err != nil {
		return err
	}
	if record == nil {
		return fmt.Errorf("spend record not found")
	}

	return s.spendRepo.Delete(id)
}
