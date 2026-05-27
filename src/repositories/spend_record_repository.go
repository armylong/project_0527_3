package repositories

import (
	"database/sql"
	"fmt"

	"pacing-service/src/models"
)

type SpendRecordRepository struct {
	db *sql.DB
}

func NewSpendRecordRepository(db *sql.DB) *SpendRecordRepository {
	return &SpendRecordRepository{db: db}
}

func (r *SpendRecordRepository) Create(record *models.SpendRecord) (int64, error) {
	result, err := r.db.Exec(
		`INSERT INTO spend_records (campaign_id, date, amount, description) VALUES (?, ?, ?, ?)`,
		record.CampaignID, record.Date, record.Amount, record.Description,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to create spend record: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get last insert id: %w", err)
	}
	return id, nil
}

func (r *SpendRecordRepository) CreateBatch(records []models.SpendRecord) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`INSERT INTO spend_records (campaign_id, date, amount, description) VALUES (?, ?, ?, ?)`)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for _, record := range records {
		_, err := stmt.Exec(record.CampaignID, record.Date, record.Amount, record.Description)
		if err != nil {
			return fmt.Errorf("failed to insert spend record: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}

func (r *SpendRecordRepository) GetByID(id int64) (*models.SpendRecord, error) {
	record := &models.SpendRecord{}
	err := r.db.QueryRow(
		`SELECT id, campaign_id, date, amount, description, created_at FROM spend_records WHERE id = ?`,
		id,
	).Scan(&record.ID, &record.CampaignID, &record.Date, &record.Amount, &record.Description, &record.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get spend record: %w", err)
	}
	return record, nil
}

func (r *SpendRecordRepository) GetByCampaignID(campaignID int64) ([]*models.SpendRecord, error) {
	rows, err := r.db.Query(
		`SELECT id, campaign_id, date, amount, description, created_at FROM spend_records WHERE campaign_id = ? ORDER BY date DESC`,
		campaignID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query spend records: %w", err)
	}
	defer rows.Close()

	var records []*models.SpendRecord
	for rows.Next() {
		record := &models.SpendRecord{}
		if err := rows.Scan(&record.ID, &record.CampaignID, &record.Date, &record.Amount, &record.Description, &record.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan spend record: %w", err)
		}
		records = append(records, record)
	}
	return records, nil
}

func (r *SpendRecordRepository) GetTotalSpendByCampaignID(campaignID int64) (float64, error) {
	var total float64
	err := r.db.QueryRow(
		`SELECT COALESCE(SUM(amount), 0) FROM spend_records WHERE campaign_id = ?`,
		campaignID,
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("failed to get total spend: %w", err)
	}
	return total, nil
}

func (r *SpendRecordRepository) GetSpendByDateRange(campaignID int64, startDate, endDate string) (float64, error) {
	var total float64
	err := r.db.QueryRow(
		`SELECT COALESCE(SUM(amount), 0) FROM spend_records WHERE campaign_id = ? AND date >= ? AND date <= ?`,
		campaignID, startDate, endDate,
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("failed to get spend by date range: %w", err)
	}
	return total, nil
}

func (r *SpendRecordRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM spend_records WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("failed to delete spend record: %w", err)
	}
	return nil
}
