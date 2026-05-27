package repositories

import (
	"database/sql"
	"fmt"

	"pacing-service/src/models"
)

type CreativeStatusRepository struct {
	db *sql.DB
}

func NewCreativeStatusRepository(db *sql.DB) *CreativeStatusRepository {
	return &CreativeStatusRepository{db: db}
}

func (r *CreativeStatusRepository) Create(status *models.CreativeStatus) (int64, error) {
	result, err := r.db.Exec(
		`INSERT INTO creative_statuses (campaign_id, creative_id, status, impressions, clicks) VALUES (?, ?, ?, ?, ?)`,
		status.CampaignID, status.CreativeID, status.Status, status.Impressions, status.Clicks,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to create creative status: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get last insert id: %w", err)
	}
	return id, nil
}

func (r *CreativeStatusRepository) GetByID(id int64) (*models.CreativeStatus, error) {
	status := &models.CreativeStatus{}
	err := r.db.QueryRow(
		`SELECT id, campaign_id, creative_id, status, impressions, clicks, created_at, updated_at FROM creative_statuses WHERE id = ?`,
		id,
	).Scan(&status.ID, &status.CampaignID, &status.CreativeID, &status.Status, &status.Impressions, &status.Clicks, &status.CreatedAt, &status.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get creative status: %w", err)
	}
	return status, nil
}

func (r *CreativeStatusRepository) GetByCampaignID(campaignID int64) ([]*models.CreativeStatus, error) {
	rows, err := r.db.Query(
		`SELECT id, campaign_id, creative_id, status, impressions, clicks, created_at, updated_at FROM creative_statuses WHERE campaign_id = ? ORDER BY created_at DESC`,
		campaignID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query creative statuses: %w", err)
	}
	defer rows.Close()

	var statuses []*models.CreativeStatus
	for rows.Next() {
		status := &models.CreativeStatus{}
		if err := rows.Scan(&status.ID, &status.CampaignID, &status.CreativeID, &status.Status, &status.Impressions, &status.Clicks, &status.CreatedAt, &status.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan creative status: %w", err)
		}
		statuses = append(statuses, status)
	}
	return statuses, nil
}

func (r *CreativeStatusRepository) GetActiveByCampaignID(campaignID int64) ([]*models.CreativeStatus, error) {
	rows, err := r.db.Query(
		`SELECT id, campaign_id, creative_id, status, impressions, clicks, created_at, updated_at FROM creative_statuses WHERE campaign_id = ? AND status = 'active' ORDER BY created_at DESC`,
		campaignID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query active creative statuses: %w", err)
	}
	defer rows.Close()

	var statuses []*models.CreativeStatus
	for rows.Next() {
		status := &models.CreativeStatus{}
		if err := rows.Scan(&status.ID, &status.CampaignID, &status.CreativeID, &status.Status, &status.Impressions, &status.Clicks, &status.CreatedAt, &status.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan creative status: %w", err)
		}
		statuses = append(statuses, status)
	}
	return statuses, nil
}

func (r *CreativeStatusRepository) CountByCampaignID(campaignID int64) (int, int, error) {
	var total, active int
	err := r.db.QueryRow(
		`SELECT COUNT(*) FROM creative_statuses WHERE campaign_id = ?`,
		campaignID,
	).Scan(&total)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to count creatives: %w", err)
	}

	err = r.db.QueryRow(
		`SELECT COUNT(*) FROM creative_statuses WHERE campaign_id = ? AND status = 'active'`,
		campaignID,
	).Scan(&active)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to count active creatives: %w", err)
	}

	return total, active, nil
}

func (r *CreativeStatusRepository) Update(status *models.CreativeStatus) error {
	_, err := r.db.Exec(
		`UPDATE creative_statuses SET status = ?, impressions = ?, clicks = ?, updated_at = datetime('now') WHERE id = ?`,
		status.Status, status.Impressions, status.Clicks, status.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update creative status: %w", err)
	}
	return nil
}

func (r *CreativeStatusRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM creative_statuses WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("failed to delete creative status: %w", err)
	}
	return nil
}
