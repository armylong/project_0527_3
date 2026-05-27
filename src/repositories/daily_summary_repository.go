package repositories

import (
	"database/sql"
	"fmt"
	"time"

	"pacing-service/src/models"
)

type DailySummaryRepository struct {
	db *sql.DB
}

func NewDailySummaryRepository(db *sql.DB) *DailySummaryRepository {
	return &DailySummaryRepository{db: db}
}

func (r *DailySummaryRepository) Create(summary *models.DailySummary) (int64, error) {
	result, err := r.db.Exec(
		`INSERT INTO daily_summaries (campaign_id, date, total_spend, total_conversions, avg_cpa, budget_used_pct, time_progress, recommendation) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		summary.CampaignID, summary.Date, summary.TotalSpend, summary.TotalConversions, summary.AvgCPA, summary.BudgetUsedPct, summary.TimeProgress, summary.Recommendation,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to create daily summary: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get last insert id: %w", err)
	}
	return id, nil
}

func (r *DailySummaryRepository) GetByID(id int64) (*models.DailySummary, error) {
	summary := &models.DailySummary{}
	err := r.db.QueryRow(
		`SELECT id, campaign_id, date, total_spend, total_conversions, avg_cpa, budget_used_pct, time_progress, recommendation, created_at FROM daily_summaries WHERE id = ?`,
		id,
	).Scan(&summary.ID, &summary.CampaignID, &summary.Date, &summary.TotalSpend, &summary.TotalConversions, &summary.AvgCPA, &summary.BudgetUsedPct, &summary.TimeProgress, &summary.Recommendation, &summary.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get daily summary: %w", err)
	}
	return summary, nil
}

func (r *DailySummaryRepository) GetByCampaignID(campaignID int64, limit int) ([]*models.DailySummary, error) {
	rows, err := r.db.Query(
		`SELECT id, campaign_id, date, total_spend, total_conversions, avg_cpa, budget_used_pct, time_progress, recommendation, created_at FROM daily_summaries WHERE campaign_id = ? ORDER BY date DESC LIMIT ?`,
		campaignID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query daily summaries: %w", err)
	}
	defer rows.Close()

	var summaries []*models.DailySummary
	for rows.Next() {
		summary := &models.DailySummary{}
		if err := rows.Scan(&summary.ID, &summary.CampaignID, &summary.Date, &summary.TotalSpend, &summary.TotalConversions, &summary.AvgCPA, &summary.BudgetUsedPct, &summary.TimeProgress, &summary.Recommendation, &summary.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan daily summary: %w", err)
		}
		summaries = append(summaries, summary)
	}
	return summaries, nil
}

func (r *DailySummaryRepository) GetByDateRange(campaignID int64, startDate, endDate string) ([]*models.DailySummary, error) {
	rows, err := r.db.Query(
		`SELECT id, campaign_id, date, total_spend, total_conversions, avg_cpa, budget_used_pct, time_progress, recommendation, created_at FROM daily_summaries WHERE campaign_id = ? AND date >= ? AND date <= ? ORDER BY date DESC`,
		campaignID, startDate, endDate,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query daily summaries by date range: %w", err)
	}
	defer rows.Close()

	var summaries []*models.DailySummary
	for rows.Next() {
		summary := &models.DailySummary{}
		if err := rows.Scan(&summary.ID, &summary.CampaignID, &summary.Date, &summary.TotalSpend, &summary.TotalConversions, &summary.AvgCPA, &summary.BudgetUsedPct, &summary.TimeProgress, &summary.Recommendation, &summary.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan daily summary: %w", err)
		}
		summaries = append(summaries, summary)
	}
	return summaries, nil
}

func (r *DailySummaryRepository) GetLatestByCampaignID(campaignID int64) (*models.DailySummary, error) {
	summary := &models.DailySummary{}
	err := r.db.QueryRow(
		`SELECT id, campaign_id, date, total_spend, total_conversions, avg_cpa, budget_used_pct, time_progress, recommendation, created_at FROM daily_summaries WHERE campaign_id = ? ORDER BY date DESC LIMIT 1`,
		campaignID,
	).Scan(&summary.ID, &summary.CampaignID, &summary.Date, &summary.TotalSpend, &summary.TotalConversions, &summary.AvgCPA, &summary.BudgetUsedPct, &summary.TimeProgress, &summary.Recommendation, &summary.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get latest daily summary: %w", err)
	}
	return summary, nil
}

func (r *DailySummaryRepository) Upsert(summary *models.DailySummary) error {
	existing, err := r.GetByID(summary.ID)
	if err != nil {
		return err
	}

	if existing != nil {
		_, err = r.db.Exec(
			`UPDATE daily_summaries SET total_spend = ?, total_conversions = ?, avg_cpa = ?, budget_used_pct = ?, time_progress = ?, recommendation = ? WHERE campaign_id = ? AND date = ?`,
			summary.TotalSpend, summary.TotalConversions, summary.AvgCPA, summary.BudgetUsedPct, summary.TimeProgress, summary.Recommendation, summary.CampaignID, summary.Date,
		)
	} else {
		_, err = r.db.Exec(
			`INSERT INTO daily_summaries (campaign_id, date, total_spend, total_conversions, avg_cpa, budget_used_pct, time_progress, recommendation) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			summary.CampaignID, summary.Date, summary.TotalSpend, summary.TotalConversions, summary.AvgCPA, summary.BudgetUsedPct, summary.TimeProgress, summary.Recommendation,
		)
	}

	if err != nil {
		return fmt.Errorf("failed to upsert daily summary: %w", err)
	}
	return nil
}

func (r *DailySummaryRepository) DeleteOlderThan(days int) error {
	cutoffDate := time.Now().AddDate(0, 0, -days)
	_, err := r.db.Exec(`DELETE FROM daily_summaries WHERE date < ?`, cutoffDate)
	if err != nil {
		return fmt.Errorf("failed to delete old daily summaries: %w", err)
	}
	return nil
}
