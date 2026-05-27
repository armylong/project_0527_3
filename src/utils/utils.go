package utils

import (
	"math"
	"time"
)

func CalculateBudgetProgress(spent, totalBudget float64) float64 {
	if totalBudget <= 0 {
		return 0
	}
	progress := spent / totalBudget * 100
	return math.Round(progress*100) / 100
}

func CalculateTimeProgress(startDate, endDate time.Time) float64 {
	now := time.Now()
	totalDuration := endDate.Sub(startDate)
	if totalDuration <= 0 {
		return 100
	}
	elapsed := now.Sub(startDate)
	if elapsed <= 0 {
		return 0
	}
	if elapsed >= totalDuration {
		return 100
	}
	progress := float64(elapsed) / float64(totalDuration) * 100
	return math.Round(progress*100) / 100
}

func CalculateRemainingDays(endDate time.Time) int {
	now := time.Now()
	if now.After(endDate) {
		return 0
	}
	remaining := endDate.Sub(now)
	days := int(remaining.Hours() / 24)
	if days < 1 && remaining.Hours() > 0 {
		return 1
	}
	return days
}

func CalculateCPA(totalSpend float64, totalConversions int64) float64 {
	if totalConversions <= 0 {
		return 0
	}
	cpa := totalSpend / float64(totalConversions)
	return math.Round(cpa*100) / 100
}

func CalculateDailyBudget(totalBudget float64, totalDays int) float64 {
	if totalDays <= 0 {
		return 0
	}
	return math.Round((totalBudget/float64(totalDays))*100) / 100
}

func IsNearPeriodEnd(remainingDays, totalDays int) bool {
	if totalDays <= 0 {
		return false
	}
	threshold := 0.2
	return float64(remainingDays)/float64(totalDays) <= threshold
}

func CalculateDeviationWeight(remainingDays, totalDays int) float64 {
	if totalDays <= 0 {
		return 1.0
	}
	elapsedRatio := 1.0 - float64(remainingDays)/float64(totalDays)
	baseWeight := 1.0
	maxWeight := 2.0
	weight := baseWeight + (maxWeight-baseWeight)*elapsedRatio
	return math.Round(weight*100) / 100
}

func IsOverspend(budgetProgress, timeProgress float64) bool {
	return budgetProgress > timeProgress
}

func IsUnderspend(budgetProgress, timeProgress float64) bool {
	return budgetProgress < timeProgress
}

func IsCPAExceeded(currentCPA, targetCPA float64) bool {
	return currentCPA > targetCPA && targetCPA > 0
}

func NormalizeRecommendation(action string) string {
	switch action {
	case "PAUSE", "STOP", "SUSPEND":
		return "PAUSE"
	case "ACCELERATE", "SPEED_UP", "INCREASE":
		return "ACCELERATE"
	case "DECELERATE", "SLOW_DOWN", "REDUCE":
		return "DECELERATE"
	case "MAINTAIN", "KEEP", "HOLD":
		return "MAINTAIN"
	default:
		return "MAINTAIN"
	}
}

func GetPeriodDays(startDate, endDate time.Time) int {
	days := int(endDate.Sub(startDate).Hours()/24) + 1
	if days < 1 {
		return 1
	}
	return days
}
