package services

import (
	"fmt"

	"pacing-service/src/dto"
	"pacing-service/src/models"
	"pacing-service/src/repositories"
)

type ConversionRecordService struct {
	conversionRepo *repositories.ConversionRecordRepository
	campaignRepo   *repositories.CampaignRepository
}

func NewConversionRecordService(conversionRepo *repositories.ConversionRecordRepository, campaignRepo *repositories.CampaignRepository) *ConversionRecordService {
	return &ConversionRecordService{
		conversionRepo: conversionRepo,
		campaignRepo:   campaignRepo,
	}
}

func (s *ConversionRecordService) ImportConversionRecord(dto *dto.ConversionRecordCreateDTO) (*models.ConversionRecord, error) {
	campaign, err := s.campaignRepo.GetByID(dto.CampaignID)
	if err != nil {
		return nil, err
	}
	if campaign == nil {
		return nil, fmt.Errorf("campaign not found")
	}

	record := &models.ConversionRecord{
		CampaignID:      dto.CampaignID,
		Date:            dto.Date,
		ConversionCount: dto.ConversionCount,
		Revenue:         dto.Revenue,
	}

	id, err := s.conversionRepo.Create(record)
	if err != nil {
		return nil, err
	}

	record.ID = id
	return record, nil
}

func (s *ConversionRecordService) ImportConversionRecordsBatch(dto *dto.ConversionRecordBatchDTO) (int, error) {
	campaign, err := s.campaignRepo.GetByID(dto.Records[0].CampaignID)
	if err != nil {
		return 0, err
	}
	if campaign == nil {
		return 0, fmt.Errorf("campaign not found")
	}

	var records []models.ConversionRecord
	for _, r := range dto.Records {
		records = append(records, models.ConversionRecord{
			CampaignID:      r.CampaignID,
			Date:            r.Date,
			ConversionCount: r.ConversionCount,
			Revenue:         r.Revenue,
		})
	}

	if err := s.conversionRepo.CreateBatch(records); err != nil {
		return 0, err
	}

	return len(records), nil
}

func (s *ConversionRecordService) GetConversionRecord(id int64) (*models.ConversionRecord, error) {
	record, err := s.conversionRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if record == nil {
		return nil, fmt.Errorf("conversion record not found")
	}
	return record, nil
}

func (s *ConversionRecordService) GetConversionRecordsByCampaign(campaignID int64) ([]*models.ConversionRecord, error) {
	return s.conversionRepo.GetByCampaignID(campaignID)
}

func (s *ConversionRecordService) GetTotalConversions(campaignID int64) (int64, error) {
	return s.conversionRepo.GetTotalConversionsByCampaignID(campaignID)
}

func (s *ConversionRecordService) DeleteConversionRecord(id int64) error {
	record, err := s.conversionRepo.GetByID(id)
	if err != nil {
		return err
	}
	if record == nil {
		return fmt.Errorf("conversion record not found")
	}

	return s.conversionRepo.Delete(id)
}
