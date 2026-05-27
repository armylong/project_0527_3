package repositories

import (
	"database/sql"
	"fmt"

	"pacing-service/src/models"
)

type BudgetPeriodRepository struct {
	db *sql.DB
}

func NewBudgetPeriodRepository(db *sql.DB) *BudgetPeriodRepository {
	return &BudgetPeriodRepository{db: db}
}

func (r *BudgetPeriodRepository) Create(period *models.BudgetPeriod) (int64, error) {
	result, err := r.db.Exec(
		`INSERT INTO budget_periods (campaign_id, period_start, period_end, daily_budget, total_budget) VALUES (?, ?, ?, ?, ?)`,
		period.CampaignID, period.PeriodStart, period.PeriodEnd, period.DailyBudget, period.TotalBudget,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to create budget period: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get last insert id: %w", err)
	}
	return id, nil
}

func (r *BudgetPeriodRepository) GetByID(id int64) (*models.BudgetPeriod, error) {
	period := &models.BudgetPeriod{}
	err := r.db.QueryRow(
		`SELECT id, campaign_id, period_start, period_end, daily_budget, total_budget, created_at FROM budget_periods WHERE id = ?`,
		id,
	).Scan(&period.ID, &period.CampaignID, &period.PeriodStart, &period.PeriodEnd, &period.DailyBudget, &period.TotalBudget, &period.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get budget period: %w", err)
	}
	return period, nil
}

func (r *BudgetPeriodRepository) GetByCampaignID(campaignID int64) ([]*models.BudgetPeriod, error) {
	rows, err := r.db.Query(
		`SELECT id, campaign_id, period_start, period_end, daily_budget, total_budget, created_at FROM budget_periods WHERE campaign_id = ? ORDER BY period_start DESC`,
		campaignID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query budget periods: %w", err)
	}
	defer rows.Close()

	var periods []*models.BudgetPeriod
	for rows.Next() {
		period := &models.BudgetPeriod{}
		if err := rows.Scan(&period.ID, &period.CampaignID, &period.PeriodStart, &period.PeriodEnd, &period.DailyBudget, &period.TotalBudget, &period.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan budget period: %w", err)
		}
		periods = append(periods, period)
	}
	return periods, nil
}

func (r *BudgetPeriodRepository) GetCurrentPeriod(campaignID int64) (*models.BudgetPeriod, error) {
	period := &models.BudgetPeriod{}
	err := r.db.QueryRow(
		`SELECT id, campaign_id, period_start, period_end, daily_budget, total_budget, created_at FROM budget_periods WHERE campaign_id = ? AND period_start <= datetime('now') AND period_end >= datetime('now') ORDER BY period_start DESC LIMIT 1`,
		campaignID,
	).Scan(&period.ID, &period.CampaignID, &period.PeriodStart, &period.PeriodEnd, &period.DailyBudget, &period.TotalBudget, &period.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get current budget period: %w", err)
	}
	return period, nil
}

func (r *BudgetPeriodRepository) Update(period *models.BudgetPeriod) error {
	_, err := r.db.Exec(
		`UPDATE budget_periods SET period_start = ?, period_end = ?, daily_budget = ?, total_budget = ? WHERE id = ?`,
		period.PeriodStart, period.PeriodEnd, period.DailyBudget, period.TotalBudget, period.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update budget period: %w", err)
	}
	return nil
}

func (r *BudgetPeriodRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM budget_periods WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("failed to delete budget period: %w", err)
	}
	return nil
}
