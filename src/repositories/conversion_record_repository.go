package repositories

import (
	"database/sql"
	"fmt"

	"pacing-service/src/models"
)

type ConversionRecordRepository struct {
	db *sql.DB
}

func NewConversionRecordRepository(db *sql.DB) *ConversionRecordRepository {
	return &ConversionRecordRepository{db: db}
}

func (r *ConversionRecordRepository) Create(record *models.ConversionRecord) (int64, error) {
	result, err := r.db.Exec(
		`INSERT INTO conversion_records (campaign_id, date, conversion_count, revenue) VALUES (?, ?, ?, ?)`,
		record.CampaignID, record.Date, record.ConversionCount, record.Revenue,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to create conversion record: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get last insert id: %w", err)
	}
	return id, nil
}

func (r *ConversionRecordRepository) CreateBatch(records []models.ConversionRecord) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`INSERT INTO conversion_records (campaign_id, date, conversion_count, revenue) VALUES (?, ?, ?, ?)`)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for _, record := range records {
		_, err := stmt.Exec(record.CampaignID, record.Date, record.ConversionCount, record.Revenue)
		if err != nil {
			return fmt.Errorf("failed to insert conversion record: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}

func (r *ConversionRecordRepository) GetByID(id int64) (*models.ConversionRecord, error) {
	record := &models.ConversionRecord{}
	err := r.db.QueryRow(
		`SELECT id, campaign_id, date, conversion_count, revenue, created_at FROM conversion_records WHERE id = ?`,
		id,
	).Scan(&record.ID, &record.CampaignID, &record.Date, &record.ConversionCount, &record.Revenue, &record.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get conversion record: %w", err)
	}
	return record, nil
}

func (r *ConversionRecordRepository) GetByCampaignID(campaignID int64) ([]*models.ConversionRecord, error) {
	rows, err := r.db.Query(
		`SELECT id, campaign_id, date, conversion_count, revenue, created_at FROM conversion_records WHERE campaign_id = ? ORDER BY date DESC`,
		campaignID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query conversion records: %w", err)
	}
	defer rows.Close()

	var records []*models.ConversionRecord
	for rows.Next() {
		record := &models.ConversionRecord{}
		if err := rows.Scan(&record.ID, &record.CampaignID, &record.Date, &record.ConversionCount, &record.Revenue, &record.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan conversion record: %w", err)
		}
		records = append(records, record)
	}
	return records, nil
}

func (r *ConversionRecordRepository) GetTotalConversionsByCampaignID(campaignID int64) (int64, error) {
	var total int64
	err := r.db.QueryRow(
		`SELECT COALESCE(SUM(conversion_count), 0) FROM conversion_records WHERE campaign_id = ?`,
		campaignID,
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("failed to get total conversions: %w", err)
	}
	return total, nil
}

func (r *ConversionRecordRepository) GetConversionsByDateRange(campaignID int64, startDate, endDate string) (int64, error) {
	var total int64
	err := r.db.QueryRow(
		`SELECT COALESCE(SUM(conversion_count), 0) FROM conversion_records WHERE campaign_id = ? AND date >= ? AND date <= ?`,
		campaignID, startDate, endDate,
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("failed to get conversions by date range: %w", err)
	}
	return total, nil
}

func (r *ConversionRecordRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM conversion_records WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("failed to delete conversion record: %w", err)
	}
	return nil
}
