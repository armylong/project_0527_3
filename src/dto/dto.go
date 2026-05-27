package dto

import (
	"time"
)

type CampaignCreateDTO struct {
	Name      string    `json:"name" binding:"required"`
	Budget    float64   `json:"budget" binding:"required,gt=0"`
	TargetCPA float64   `json:"target_cpa" binding:"required,gt=0"`
	Status    string    `json:"status" binding:"required"`
	StartDate time.Time `json:"start_date" binding:"required"`
	EndDate   time.Time `json:"end_date" binding:"required"`
}

type CampaignUpdateDTO struct {
	Name      string    `json:"name"`
	Budget    float64   `json:"budget"`
	TargetCPA float64   `json:"target_cpa"`
	Status    string    `json:"status"`
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}

type CampaignResponseDTO struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Budget      float64   `json:"budget"`
	TargetCPA   float64   `json:"target_cpa"`
	Status      string    `json:"status"`
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
}

type BudgetPeriodCreateDTO struct {
	CampaignID  int64     `json:"campaign_id" binding:"required"`
	PeriodStart time.Time `json:"period_start" binding:"required"`
	PeriodEnd   time.Time `json:"period_end" binding:"required"`
	DailyBudget float64   `json:"daily_budget" binding:"required,gt=0"`
	TotalBudget float64   `json:"total_budget" binding:"required,gt=0"`
}

type BudgetPeriodResponseDTO struct {
	ID            int64     `json:"id"`
	CampaignID    int64     `json:"campaign_id"`
	PeriodStart   time.Time `json:"period_start"`
	PeriodEnd     time.Time `json:"period_end"`
	DailyBudget   float64   `json:"daily_budget"`
	TotalBudget   float64   `json:"total_budget"`
}

type SpendRecordCreateDTO struct {
	CampaignID  int64     `json:"campaign_id" binding:"required"`
	Date        time.Time `json:"date" binding:"required"`
	Amount      float64   `json:"amount" binding:"required,gt=0"`
	Description string    `json:"description"`
}

type SpendRecordBatchDTO struct {
	Records []SpendRecordCreateDTO `json:"records" binding:"required"`
}

type ConversionRecordCreateDTO struct {
	CampaignID      int64     `json:"campaign_id" binding:"required"`
	Date            time.Time `json:"date" binding:"required"`
	ConversionCount int64     `json:"conversion_count" binding:"required,gte=0"`
	Revenue         float64   `json:"revenue" binding:"gte=0"`
}

type ConversionRecordBatchDTO struct {
	Records []ConversionRecordCreateDTO `json:"records" binding:"required"`
}

type CreativeStatusDTO struct {
	CampaignID  int64  `json:"campaign_id" binding:"required"`
	CreativeID  string `json:"creative_id" binding:"required"`
	Status      string `json:"status" binding:"required"`
	Impressions int64  `json:"impressions"`
	Clicks      int64  `json:"clicks"`
}

type PacingEvaluateDTO struct {
	CampaignID int64 `json:"campaign_id" binding:"required"`
}

type PacingEvaluateResponseDTO struct {
	CampaignID       int64   `json:"campaign_id"`
	Recommendation   string  `json:"recommendation"`
	Action           string  `json:"action"`
	Confidence       float64 `json:"confidence"`
	BudgetProgress   float64 `json:"budget_progress"`
	TimeProgress     float64 `json:"time_progress"`
	CurrentCPA       float64 `json:"current_cpa"`
	TargetCPA        float64 `json:"target_cpa"`
	TotalSpend       float64 `json:"total_spend"`
	TotalBudget      float64 `json:"total_budget"`
	TotalConversions int64   `json:"total_conversions"`
	RemainingDays    int     `json:"remaining_days"`
	CreativeCount    int     `json:"creative_count"`
	ActiveCreatives  int     `json:"active_creatives"`
	Reasons          []string `json:"reasons"`
}

type DailySummaryResponseDTO struct {
	ID               int64     `json:"id"`
	CampaignID       int64     `json:"campaign_id"`
	Date             time.Time `json:"date"`
	TotalSpend       float64   `json:"total_spend"`
	TotalConversions int64     `json:"total_conversions"`
	AvgCPA           float64   `json:"avg_cpa"`
	BudgetUsedPct    float64   `json:"budget_used_pct"`
	TimeProgress     float64   `json:"time_progress"`
	Recommendation   string    `json:"recommendation"`
}

type DailySummaryQueryDTO struct {
	CampaignID int64  `form:"campaign_id"`
	StartDate  string `form:"start_date"`
	EndDate    string `form:"end_date"`
	Page       int    `form:"page,default=1"`
	PageSize   int    `form:"page_size,default=20"`
}

type ErrorResponseDTO struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

type SuccessResponseDTO struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
