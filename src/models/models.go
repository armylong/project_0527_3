package models

import (
	"time"
)

type Campaign struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Budget      float64   `json:"budget"`
	TargetCPA   float64   `json:"target_cpa"`
	Status      string    `json:"status"`
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type BudgetPeriod struct {
	ID            int64     `json:"id"`
	CampaignID    int64     `json:"campaign_id"`
	PeriodStart   time.Time `json:"period_start"`
	PeriodEnd     time.Time `json:"period_end"`
	DailyBudget   float64   `json:"daily_budget"`
	TotalBudget   float64   `json:"total_budget"`
	CreatedAt     time.Time `json:"created_at"`
}

type SpendRecord struct {
	ID            int64     `json:"id"`
	CampaignID    int64     `json:"campaign_id"`
	Date          time.Time `json:"date"`
	Amount        float64   `json:"amount"`
	Description   string    `json:"description"`
	CreatedAt     time.Time `json:"created_at"`
}

type ConversionRecord struct {
	ID            int64     `json:"id"`
	CampaignID    int64     `json:"campaign_id"`
	Date          time.Time `json:"date"`
	ConversionCount int64   `json:"conversion_count"`
	Revenue       float64   `json:"revenue"`
	CreatedAt     time.Time `json:"created_at"`
}

type CreativeStatus struct {
	ID            int64     `json:"id"`
	CampaignID    int64     `json:"campaign_id"`
	CreativeID    string    `json:"creative_id"`
	Status        string    `json:"status"`
	Impressions   int64     `json:"impressions"`
	Clicks        int64     `json:"clicks"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type PacingRule struct {
	ID              int64   `json:"id"`
	Name            string  `json:"name"`
	RuleType        string  `json:"rule_type"`
	Condition       string  `json:"condition"`
	Threshold       float64 `json:"threshold"`
	Action          string  `json:"action"`
	Priority        int     `json:"priority"`
	Weight          float64 `json:"weight"`
	IsActive        bool    `json:"is_active"`
}

type PacingRecommendation struct {
	ID              int64     `json:"id"`
	CampaignID      int64     `json:"campaign_id"`
	Recommendation  string    `json:"recommendation"`
	Action          string    `json:"action"`
	Confidence      float64   `json:"confidence"`
	Reasons         string    `json:"reasons"`
	CalculatedAt    time.Time `json:"calculated_at"`
}

type DailySummary struct {
	ID              int64     `json:"id"`
	CampaignID      int64     `json:"campaign_id"`
	Date            time.Time `json:"date"`
	TotalSpend      float64   `json:"total_spend"`
	TotalConversions int64    `json:"total_conversions"`
	AvgCPA          float64   `json:"avg_cpa"`
	BudgetUsedPct   float64   `json:"budget_used_pct"`
	TimeProgress    float64   `json:"time_progress"`
	Recommendation  string    `json:"recommendation"`
	CreatedAt       time.Time `json:"created_at"`
}
