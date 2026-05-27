package repositories

import (
	"database/sql"
	"fmt"
	"time"

	"pacing-service/src/models"
)

type CampaignRepository struct {
	db *sql.DB
}

func NewCampaignRepository(db *sql.DB) *CampaignRepository {
	return &CampaignRepository{db: db}
}

func (r *CampaignRepository) Create(campaign *models.Campaign) (int64, error) {
	result, err := r.db.Exec(
		`INSERT INTO campaigns (name, budget, target_cpa, status, start_date, end_date) VALUES (?, ?, ?, ?, ?, ?)`,
		campaign.Name, campaign.Budget, campaign.TargetCPA, campaign.Status, campaign.StartDate, campaign.EndDate,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to create campaign: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get last insert id: %w", err)
	}
	return id, nil
}

func (r *CampaignRepository) GetByID(id int64) (*models.Campaign, error) {
	campaign := &models.Campaign{}
	err := r.db.QueryRow(
		`SELECT id, name, budget, target_cpa, status, start_date, end_date, created_at, updated_at FROM campaigns WHERE id = ?`,
		id,
	).Scan(&campaign.ID, &campaign.Name, &campaign.Budget, &campaign.TargetCPA, &campaign.Status, &campaign.StartDate, &campaign.EndDate, &campaign.CreatedAt, &campaign.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get campaign: %w", err)
	}
	return campaign, nil
}

func (r *CampaignRepository) GetAll() ([]*models.Campaign, error) {
	rows, err := r.db.Query(
		`SELECT id, name, budget, target_cpa, status, start_date, end_date, created_at, updated_at FROM campaigns ORDER BY id`,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query campaigns: %w", err)
	}
	defer rows.Close()

	var campaigns []*models.Campaign
	for rows.Next() {
		campaign := &models.Campaign{}
		if err := rows.Scan(&campaign.ID, &campaign.Name, &campaign.Budget, &campaign.TargetCPA, &campaign.Status, &campaign.StartDate, &campaign.EndDate, &campaign.CreatedAt, &campaign.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan campaign: %w", err)
		}
		campaigns = append(campaigns, campaign)
	}
	return campaigns, nil
}

func (r *CampaignRepository) Update(campaign *models.Campaign) error {
	_, err := r.db.Exec(
		`UPDATE campaigns SET name = ?, budget = ?, target_cpa = ?, status = ?, start_date = ?, end_date = ?, updated_at = ? WHERE id = ?`,
		campaign.Name, campaign.Budget, campaign.TargetCPA, campaign.Status, campaign.StartDate, campaign.EndDate, time.Now(), campaign.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update campaign: %w", err)
	}
	return nil
}

func (r *CampaignRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM campaigns WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("failed to delete campaign: %w", err)
	}
	return nil
}
