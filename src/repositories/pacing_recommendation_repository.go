package repositories

import (
	"database/sql"
	"fmt"
	"time"

	"pacing-service/src/models"
)

type PacingRecommendationRepository struct {
	db *sql.DB
}

func NewPacingRecommendationRepository(db *sql.DB) *PacingRecommendationRepository {
	return &PacingRecommendationRepository{db: db}
}

func (r *PacingRecommendationRepository) Create(rec *models.PacingRecommendation) (int64, error) {
	result, err := r.db.Exec(
		`INSERT INTO pacing_recommendations (campaign_id, recommendation, action, confidence, reasons) VALUES (?, ?, ?, ?, ?)`,
		rec.CampaignID, rec.Recommendation, rec.Action, rec.Confidence, rec.Reasons,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to create pacing recommendation: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get last insert id: %w", err)
	}
	return id, nil
}

func (r *PacingRecommendationRepository) GetByID(id int64) (*models.PacingRecommendation, error) {
	rec := &models.PacingRecommendation{}
	err := r.db.QueryRow(
		`SELECT id, campaign_id, recommendation, action, confidence, reasons, calculated_at FROM pacing_recommendations WHERE id = ?`,
		id,
	).Scan(&rec.ID, &rec.CampaignID, &rec.Recommendation, &rec.Action, &rec.Confidence, &rec.Reasons, &rec.CalculatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get pacing recommendation: %w", err)
	}
	return rec, nil
}

func (r *PacingRecommendationRepository) GetByCampaignID(campaignID int64, limit int) ([]*models.PacingRecommendation, error) {
	rows, err := r.db.Query(
		`SELECT id, campaign_id, recommendation, action, confidence, reasons, calculated_at FROM pacing_recommendations WHERE campaign_id = ? ORDER BY calculated_at DESC LIMIT ?`,
		campaignID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query pacing recommendations: %w", err)
	}
	defer rows.Close()

	var recs []*models.PacingRecommendation
	for rows.Next() {
		rec := &models.PacingRecommendation{}
		if err := rows.Scan(&rec.ID, &rec.CampaignID, &rec.Recommendation, &rec.Action, &rec.Confidence, &rec.Reasons, &rec.CalculatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan pacing recommendation: %w", err)
		}
		recs = append(recs, rec)
	}
	return recs, nil
}

func (r *PacingRecommendationRepository) GetLatestByCampaignID(campaignID int64) (*models.PacingRecommendation, error) {
	rec := &models.PacingRecommendation{}
	err := r.db.QueryRow(
		`SELECT id, campaign_id, recommendation, action, confidence, reasons, calculated_at FROM pacing_recommendations WHERE campaign_id = ? ORDER BY calculated_at DESC LIMIT 1`,
		campaignID,
	).Scan(&rec.ID, &rec.CampaignID, &rec.Recommendation, &rec.Action, &rec.Confidence, &rec.Reasons, &rec.CalculatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get latest pacing recommendation: %w", err)
	}
	return rec, nil
}

func (r *PacingRecommendationRepository) GetRecentRecommendations(hours int) ([]*models.PacingRecommendation, error) {
	rows, err := r.db.Query(
		`SELECT id, campaign_id, recommendation, action, confidence, reasons, calculated_at FROM pacing_recommendations WHERE calculated_at >= datetime('now', ? || ' hours') ORDER BY calculated_at DESC`,
		fmt.Sprintf("-%d", hours),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query recent pacing recommendations: %w", err)
	}
	defer rows.Close()

	var recs []*models.PacingRecommendation
	for rows.Next() {
		rec := &models.PacingRecommendation{}
		if err := rows.Scan(&rec.ID, &rec.CampaignID, &rec.Recommendation, &rec.Action, &rec.Confidence, &rec.Reasons, &rec.CalculatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan pacing recommendation: %w", err)
		}
		recs = append(recs, rec)
	}
	return recs, nil
}

func (r *PacingRecommendationRepository) DeleteOlderThan(days int) error {
	cutoffDate := time.Now().AddDate(0, 0, -days)
	_, err := r.db.Exec(`DELETE FROM pacing_recommendations WHERE calculated_at < ?`, cutoffDate)
	if err != nil {
		return fmt.Errorf("failed to delete old pacing recommendations: %w", err)
	}
	return nil
}
