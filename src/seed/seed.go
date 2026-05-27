package seed

import (
	"database/sql"
	"fmt"
	"time"
)

type Seeder struct {
	db *sql.DB
}

func NewSeeder(db *sql.DB) *Seeder {
	return &Seeder{db: db}
}

func (s *Seeder) SeedAll() error {
	if err := s.SeedCampaigns(); err != nil {
		return fmt.Errorf("failed to seed campaigns: %w", err)
	}

	if err := s.SeedBudgetPeriods(); err != nil {
		return fmt.Errorf("failed to seed budget periods: %w", err)
	}

	if err := s.SeedSpendRecords(); err != nil {
		return fmt.Errorf("failed to seed spend records: %w", err)
	}

	if err := s.SeedConversionRecords(); err != nil {
		return fmt.Errorf("failed to seed conversion records: %w", err)
	}

	if err := s.SeedCreativeStatuses(); err != nil {
		return fmt.Errorf("failed to seed creative statuses: %w", err)
	}

	if err := s.SeedPacingRules(); err != nil {
		return fmt.Errorf("failed to seed pacing rules: %w", err)
	}

	if err := s.SeedDailySummaries(); err != nil {
		return fmt.Errorf("failed to seed daily summaries: %w", err)
	}

	return nil
}

func (s *Seeder) SeedCampaigns() error {
	campaigns := []struct {
		name        string
		budget      float64
		targetCPA   float64
		status      string
		startDate   string
		endDate     string
	}{
		{"618大促活动", 100000, 50, "active", "2026-05-01", "2026-05-31"},
		{"618预热推广", 50000, 45, "active", "2026-05-15", "2026-06-18"},
		{"新品首发", 80000, 60, "active", "2026-05-10", "2026-06-10"},
		{"品牌曝光计划", 120000, 80, "active", "2026-04-01", "2026-05-31"},
		{"618冲刺投放", 150000, 55, "active", "2026-06-01", "2026-06-20"},
		{"日常销售促进", 30000, 40, "active", "2026-05-01", "2026-07-31"},
		{"会员日活动", 45000, 48, "active", "2026-05-20", "2026-05-25"},
		{"母亲节专题", 60000, 52, "completed", "2026-05-01", "2026-05-15"},
		{"父亲节预热", 55000, 50, "active", "2026-06-01", "2026-06-20"},
		{"夏季清凉季", 90000, 45, "active", "2026-05-20", "2026-08-31"},
	}

	for i, c := range campaigns {
		startDate, _ := time.Parse("2006-01-02", c.startDate)
		endDate, _ := time.Parse("2006-01-02", c.endDate)
		_, err := s.db.Exec(
			`INSERT INTO campaigns (name, budget, target_cpa, status, start_date, end_date) VALUES (?, ?, ?, ?, ?, ?)`,
			c.name, c.budget, c.targetCPA, c.status, startDate, endDate,
		)
		if err != nil {
			return fmt.Errorf("failed to insert campaign %d: %w", i+1, err)
		}
	}

	return nil
}

func (s *Seeder) SeedBudgetPeriods() error {
	periods := []struct {
		campaignID  int
		periodStart string
		periodEnd   string
		dailyBudget float64
		totalBudget float64
	}{
		{1, "2026-05-01", "2026-05-31", 3225.81, 100000},
		{2, "2026-05-15", "2026-06-18", 1612.90, 50000},
		{3, "2026-05-10", "2026-06-10", 2580.65, 80000},
		{4, "2026-04-01", "2026-05-31", 3870.97, 120000},
		{5, "2026-06-01", "2026-06-20", 7500.00, 150000},
		{6, "2026-05-01", "2026-07-31", 322.58, 30000},
		{7, "2026-05-20", "2026-05-25", 9000.00, 45000},
		{8, "2026-05-01", "2026-05-15", 4000.00, 60000},
		{9, "2026-06-01", "2026-06-20", 2750.00, 55000},
		{10, "2026-05-20", "2026-08-31", 967.74, 90000},
	}

	for i, p := range periods {
		start, _ := time.Parse("2006-01-02", p.periodStart)
		end, _ := time.Parse("2006-01-02", p.periodEnd)
		_, err := s.db.Exec(
			`INSERT INTO budget_periods (campaign_id, period_start, period_end, daily_budget, total_budget) VALUES (?, ?, ?, ?, ?)`,
			p.campaignID, start, end, p.dailyBudget, p.totalBudget,
		)
		if err != nil {
			return fmt.Errorf("failed to insert budget period %d: %w", i+1, err)
		}
	}

	return nil
}

func (s *Seeder) SeedSpendRecords() error {
	spendData := []struct {
		campaignID  int
		date        string
		amount      float64
		description string
	}{
		{1, "2026-05-01", 3500, "首页 banner 广告"},
		{1, "2026-05-02", 3200, "搜索推广"},
		{1, "2026-05-03", 3800, "信息流广告"},
		{1, "2026-05-04", 4100, "开屏广告"},
		{1, "2026-05-05", 3650, "详情页广告"},
		{1, "2026-05-06", 3400, "搜索推广"},
		{1, "2026-05-07", 3100, "信息流广告"},
		{1, "2026-05-08", 3550, "首页 banner 广告"},
		{1, "2026-05-09", 3900, "搜索推广"},
		{1, "2026-05-10", 4200, "开屏广告"},
		{1, "2026-05-11", 3750, "详情页广告"},
		{1, "2026-05-12", 3400, "信息流广告"},
		{2, "2026-05-15", 1800, "预热广告投放"},
		{2, "2026-05-16", 1650, "搜索推广"},
		{2, "2026-05-17", 1920, "信息流广告"},
		{2, "2026-05-18", 2100, "开屏广告"},
		{2, "2026-05-19", 1750, "首页 banner 广告"},
		{3, "2026-05-10", 2800, "新品首发推广"},
		{3, "2026-05-11", 2650, "搜索推广"},
		{3, "2026-05-12", 3000, "信息流广告"},
		{3, "2026-05-13", 2750, "开屏广告"},
		{3, "2026-05-14", 2900, "详情页广告"},
		{4, "2026-05-01", 4200, "品牌曝光"},
		{4, "2026-05-02", 4000, "搜索推广"},
		{4, "2026-05-03", 4500, "信息流广告"},
		{4, "2026-05-04", 4100, "开屏广告"},
		{4, "2026-05-05", 4300, "首页 banner 广告"},
		{5, "2026-06-01", 8000, "618冲刺投放"},
		{5, "2026-06-02", 8500, "开屏广告"},
		{5, "2026-06-03", 7800, "搜索推广"},
		{6, "2026-05-01", 350, "日常销售促进"},
		{6, "2026-05-02", 380, "搜索推广"},
		{6, "2026-05-03", 320, "信息流广告"},
		{7, "2026-05-20", 9000, "会员日活动"},
		{7, "2026-05-21", 9500, "开屏广告"},
		{7, "2026-05-22", 8800, "信息流广告"},
		{10, "2026-05-20", 1000, "夏季清凉季"},
		{10, "2026-05-21", 1100, "搜索推广"},
		{10, "2026-05-22", 950, "信息流广告"},
	}

	for i, s := range spendData {
		date, _ := time.Parse("2006-01-02", s.date)
		_, err := s.db.Exec(
			`INSERT INTO spend_records (campaign_id, date, amount, description) VALUES (?, ?, ?, ?)`,
			s.campaignID, date, s.amount, s.description,
		)
		if err != nil {
			return fmt.Errorf("failed to insert spend record %d: %w", i+1, err)
		}
	}

	return nil
}

func (s *Seeder) SeedConversionRecords() error {
	conversionData := []struct {
		campaignID      int
		date            string
		conversionCount int64
		revenue         float64
	}{
		{1, "2026-05-01", 75, 3750},
		{1, "2026-05-02", 68, 3400},
		{1, "2026-05-03", 82, 4100},
		{1, "2026-05-04", 88, 4400},
		{1, "2026-05-05", 79, 3950},
		{1, "2026-05-06", 72, 3600},
		{1, "2026-05-07", 65, 3250},
		{1, "2026-05-08", 76, 3800},
		{1, "2026-05-09", 84, 4200},
		{1, "2026-05-10", 91, 4550},
		{1, "2026-05-11", 80, 4000},
		{1, "2026-05-12", 73, 3650},
		{2, "2026-05-15", 42, 2100},
		{2, "2026-05-16", 38, 1900},
		{2, "2026-05-17", 45, 2250},
		{2, "2026-05-18", 52, 2600},
		{2, "2026-05-19", 40, 2000},
		{3, "2026-05-10", 48, 2880},
		{3, "2026-05-11", 52, 3120},
		{3, "2026-05-12", 55, 3300},
		{3, "2026-05-13", 50, 3000},
		{3, "2026-05-14", 58, 3480},
		{4, "2026-05-01", 55, 4400},
		{4, "2026-05-02", 52, 4160},
		{4, "2026-05-03", 58, 4640},
		{4, "2026-05-04", 54, 4320},
		{4, "2026-05-05", 56, 4480},
		{5, "2026-06-01", 150, 8250},
		{5, "2026-06-02", 165, 9075},
		{5, "2026-06-03", 142, 7810},
		{6, "2026-05-01", 9, 360},
		{6, "2026-05-02", 10, 400},
		{6, "2026-05-03", 8, 320},
		{7, "2026-05-20", 195, 9750},
		{7, "2026-05-21", 210, 10500},
		{7, "2026-05-22", 188, 9400},
		{10, "2026-05-20", 22, 1100},
		{10, "2026-05-21", 25, 1250},
		{10, "2026-05-22", 21, 1050},
	}

	for i, c := range conversionData {
		date, _ := time.Parse("2006-01-02", c.date)
		_, err := s.db.Exec(
			`INSERT INTO conversion_records (campaign_id, date, conversion_count, revenue) VALUES (?, ?, ?, ?)`,
			c.campaignID, date, c.conversionCount, c.revenue,
		)
		if err != nil {
			return fmt.Errorf("failed to insert conversion record %d: %w", i+1, err)
		}
	}

	return nil
}

func (s *Seeder) SeedCreativeStatuses() error {
	creativeData := []struct {
		campaignID  int
		creativeID  string
		status      string
		impressions int64
		clicks      int64
	}{
		{1, "C001-A", "active", 150000, 4500},
		{1, "C001-B", "active", 120000, 3600},
		{1, "C001-C", "active", 100000, 3000},
		{1, "C001-D", "inactive", 50000, 1500},
		{1, "C001-E", "active", 80000, 2400},
		{2, "C002-A", "active", 80000, 2400},
		{2, "C002-B", "active", 60000, 1800},
		{2, "C002-C", "inactive", 30000, 900},
		{3, "C003-A", "active", 90000, 2700},
		{3, "C003-B", "active", 75000, 2250},
		{3, "C003-C", "active", 60000, 1800},
		{3, "C003-D", "inactive", 40000, 1200},
		{4, "C004-A", "active", 200000, 6000},
		{4, "C004-B", "active", 180000, 5400},
		{4, "C004-C", "active", 150000, 4500},
		{4, "C004-D", "inactive", 100000, 3000},
		{4, "C004-E", "active", 120000, 3600},
		{5, "C005-A", "active", 250000, 7500},
		{5, "C005-B", "active", 220000, 6600},
		{5, "C005-C", "active", 200000, 6000},
		{5, "C005-D", "inactive", 150000, 4500},
		{6, "C006-A", "active", 30000, 900},
		{6, "C006-B", "active", 25000, 750},
		{7, "C007-A", "active", 180000, 5400},
		{7, "C007-B", "active", 160000, 4800},
		{7, "C007-C", "inactive", 80000, 2400},
		{8, "C008-A", "active", 100000, 3000},
		{8, "C008-B", "inactive", 60000, 1800},
		{9, "C009-A", "active", 70000, 2100},
		{9, "C009-B", "active", 50000, 1500},
		{10, "C010-A", "active", 45000, 1350},
		{10, "C010-B", "active", 38000, 1140},
		{10, "C010-C", "inactive", 20000, 600},
	}

	for i, c := range creativeData {
		_, err := s.db.Exec(
			`INSERT INTO creative_statuses (campaign_id, creative_id, status, impressions, clicks) VALUES (?, ?, ?, ?, ?)`,
			c.campaignID, c.creativeID, c.status, c.impressions, c.clicks,
		)
		if err != nil {
			return fmt.Errorf("failed to insert creative status %d: %w", i+1, err)
		}
	}

	return nil
}

func (s *Seeder) SeedPacingRules() error {
	rules := []struct {
		name       string
		ruleType   string
		condition  string
		threshold  float64
		action     string
		priority   int
		weight     float64
		isActive   bool
	}{
		{"超支警告", "budget", "overspend", 10, "DECELERATE", 100, 1.0, true},
		{"严重超支", "budget", "overspend", 20, "DECELERATE", 90, 1.5, true},
		{"欠支警告", "budget", "underspend", 10, "ACCELERATE", 100, 1.0, true},
		{"严重欠支", "budget", "underspend", 20, "ACCELERATE", 90, 1.5, true},
		{"CPA超标", "performance", "cpa_exceeded", 10, "DECELERATE", 80, 1.2, true},
		{"CPA严重超标", "performance", "cpa_exceeded", 30, "DECELERATE", 70, 1.5, true},
		{"素材不足", "creative", "low_creatives", 2, "MAINTAIN", 60, 1.0, true},
		{"周期末降速", "timing", "period_end", 20, "DECELERATE", 50, 1.3, true},
		{"转化不足", "performance", "low_conversions", 5, "MAINTAIN", 70, 1.0, true},
		{"预算耗尽", "budget", "overspend", 95, "PAUSE", 95, 2.0, true},
	}

	for i, r := range rules {
		isActive := 0
		if r.isActive {
			isActive = 1
		}
		_, err := s.db.Exec(
			`INSERT INTO pacing_rules (name, rule_type, condition, threshold, action, priority, weight, is_active) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			r.name, r.ruleType, r.condition, r.threshold, r.action, r.priority, r.weight, isActive,
		)
		if err != nil {
			return fmt.Errorf("failed to insert pacing rule %d: %w", i+1, err)
		}
	}

	return nil
}

func (s *Seeder) SeedDailySummaries() error {
	summaries := []struct {
		campaignID       int
		date             string
		totalSpend       float64
		totalConversions int64
		avgCPA           float64
		budgetUsedPct    float64
		timeProgress     float64
		recommendation   string
	}{
		{1, "2026-05-01", 3500, 75, 46.67, 3.5, 3.23, "建议维持当前节奏"},
		{1, "2026-05-02", 6700, 143, 46.85, 6.7, 6.45, "建议维持当前节奏"},
		{1, "2026-05-03", 10500, 225, 46.67, 10.5, 9.68, "建议维持当前节奏"},
		{1, "2026-05-04", 14600, 313, 46.65, 14.6, 12.90, "建议维持当前节奏"},
		{1, "2026-05-05", 18250, 392, 46.56, 18.25, 16.13, "建议维持当前节奏"},
		{2, "2026-05-15", 1800, 42, 42.86, 3.6, 2.78, "建议加速消耗"},
		{2, "2026-05-16", 3450, 80, 43.13, 6.9, 5.56, "建议维持当前节奏"},
		{2, "2026-05-17", 5370, 125, 42.96, 10.74, 8.33, "建议维持当前节奏"},
		{3, "2026-05-10", 2800, 48, 58.33, 3.5, 3.33, "建议维持当前节奏"},
		{3, "2026-05-11", 5450, 100, 54.50, 6.81, 6.67, "建议维持当前节奏"},
		{3, "2026-05-12", 8450, 155, 54.52, 10.56, 10.00, "建议维持当前节奏"},
		{4, "2026-05-01", 4200, 55, 76.36, 3.5, 33.33, "建议加速消耗"},
		{4, "2026-05-02", 8200, 107, 76.64, 6.83, 36.67, "建议加速消耗"},
		{4, "2026-05-03", 12700, 165, 76.97, 10.58, 40.00, "建议加速消耗"},
		{5, "2026-06-01", 8000, 150, 53.33, 5.33, 5.00, "建议维持当前节奏"},
		{5, "2026-06-02", 16500, 315, 52.38, 11.0, 10.00, "建议维持当前节奏"},
		{5, "2026-06-03", 24300, 457, 53.17, 16.2, 15.00, "建议维持当前节奏"},
		{6, "2026-05-01", 350, 9, 38.89, 1.17, 0.33, "建议维持当前节奏"},
		{6, "2026-05-02", 730, 19, 38.42, 2.43, 0.67, "建议维持当前节奏"},
		{6, "2026-05-03", 1050, 27, 38.89, 3.5, 1.00, "建议维持当前节奏"},
		{7, "2026-05-20", 9000, 195, 46.15, 20.0, 16.67, "建议维持当前节奏"},
		{7, "2026-05-21", 18500, 405, 45.68, 41.11, 33.33, "建议维持当前节奏"},
		{7, "2026-05-22", 27300, 593, 46.04, 60.67, 50.00, "建议降速消耗"},
		{10, "2026-05-20", 1000, 22, 45.45, 1.11, 0.33, "建议维持当前节奏"},
		{10, "2026-05-21", 2100, 47, 44.68, 2.33, 0.67, "建议维持当前节奏"},
		{10, "2026-05-22", 3050, 68, 44.85, 3.39, 1.00, "建议维持当前节奏"},
	}

	for i, s := range summaries {
		date, _ := time.Parse("2006-01-02", s.date)
		_, err := s.db.Exec(
			`INSERT INTO daily_summaries (campaign_id, date, total_spend, total_conversions, avg_cpa, budget_used_pct, time_progress, recommendation) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			s.campaignID, date, s.totalSpend, s.totalConversions, s.avgCPA, s.budgetUsedPct, s.timeProgress, s.recommendation,
		)
		if err != nil {
			return fmt.Errorf("failed to insert daily summary %d: %w", i+1, err)
		}
	}

	return nil
}

func (s *Seeder) ResetDatabase() error {
	tables := []string{
		"daily_summaries",
		"pacing_recommendations",
		"pacing_rules",
		"creative_statuses",
		"conversion_records",
		"spend_records",
		"budget_periods",
		"campaigns",
	}

	for _, table := range tables {
		if _, err := s.db.Exec(fmt.Sprintf("DELETE FROM %s", table)); err != nil {
			return fmt.Errorf("failed to delete from %s: %w", table, err)
		}
	}

	if _, err := s.db.Exec("DELETE FROM sqlite_sequence"); err != nil {
		return fmt.Errorf("failed to reset sequence: %w", err)
	}

	return nil
}
