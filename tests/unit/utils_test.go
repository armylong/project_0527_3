package utils

import (
	"math"
	"testing"
	"time"
)

func TestCalculateBudgetProgress(t *testing.T) {
	tests := []struct {
		name       string
		spent      float64
		totalBudget float64
		expected   float64
	}{
		{"Zero budget", 100, 0, 0},
		{"50% spent", 500, 1000, 50},
		{"100% spent", 1000, 1000, 100},
		{"Over budget", 1200, 1000, 120},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateBudgetProgress(tt.spent, tt.totalBudget)
			if result != tt.expected {
				t.Errorf("CalculateBudgetProgress(%v, %v) = %v, want %v", tt.spent, tt.totalBudget, result, tt.expected)
			}
		})
	}
}

func TestCalculateTimeProgress(t *testing.T) {
	startDate := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2026, 5, 31, 0, 0, 0, 0, time.UTC)

	now := time.Date(2026, 5, 16, 0, 0, 0, 0, time.UTC)

	result := CalculateTimeProgress(startDate, endDate)

	expectedProgress := 48.39
	if math.Abs(result-expectedProgress) > 0.1 {
		t.Errorf("CalculateTimeProgress() = %v, want approximately %v", result, expectedProgress)
	}
}

func TestCalculateRemainingDays(t *testing.T) {
	tests := []struct {
		name     string
		endDate  time.Time
		expected int
	}{
		{"Future date", time.Now().AddDate(0, 0, 10), 10},
		{"Past date", time.Now().AddDate(0, 0, -5), 0},
		{"Today", time.Now(), 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateRemainingDays(tt.endDate)
			if result != tt.expected {
				t.Errorf("CalculateRemainingDays() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestCalculateCPA(t *testing.T) {
	tests := []struct {
		name             string
		totalSpend       float64
		totalConversions int64
		expected         float64
	}{
		{"Zero conversions", 1000, 0, 0},
		{"Normal CPA", 1000, 20, 50},
		{"High CPA", 5000, 50, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateCPA(tt.totalSpend, tt.totalConversions)
			if result != tt.expected {
				t.Errorf("CalculateCPA(%v, %v) = %v, want %v", tt.totalSpend, tt.totalConversions, result, tt.expected)
			}
		})
	}
}

func TestIsOverspend(t *testing.T) {
	tests := []struct {
		name           string
		budgetProgress float64
		timeProgress   float64
		expected       bool
	}{
		{"Overspend", 60, 50, true},
		{"Underspend", 40, 50, false},
		{"Equal", 50, 50, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsOverspend(tt.budgetProgress, tt.timeProgress)
			if result != tt.expected {
				t.Errorf("IsOverspend(%v, %v) = %v, want %v", tt.budgetProgress, tt.timeProgress, result, tt.expected)
			}
		})
	}
}

func TestIsUnderspend(t *testing.T) {
	tests := []struct {
		name           string
		budgetProgress float64
		timeProgress   float64
		expected       bool
	}{
		{"Overspend", 60, 50, false},
		{"Underspend", 40, 50, true},
		{"Equal", 50, 50, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsUnderspend(tt.budgetProgress, tt.timeProgress)
			if result != tt.expected {
				t.Errorf("IsUnderspend(%v, %v) = %v, want %v", tt.budgetProgress, tt.timeProgress, result, tt.expected)
			}
		})
	}
}

func TestIsCPAExceeded(t *testing.T) {
	tests := []struct {
		name        string
		currentCPA  float64
		targetCPA   float64
		expected    bool
	}{
		{"CPA exceeded", 60, 50, true},
		{"CPA below target", 45, 50, false},
		{"CPA equals target", 50, 50, false},
		{"Zero target", 50, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsCPAExceeded(tt.currentCPA, tt.targetCPA)
			if result != tt.expected {
				t.Errorf("IsCPAExceeded(%v, %v) = %v, want %v", tt.currentCPA, tt.targetCPA, result, tt.expected)
			}
		})
	}
}

func TestNormalizeRecommendation(t *testing.T) {
	tests := []struct {
		name     string
		action   string
		expected string
	}{
		{"Pause variations", "STOP", "PAUSE"},
		{"Accelerate variations", "SPEED_UP", "ACCELERATE"},
		{"Decelerate variations", "SLOW_DOWN", "DECELERATE"},
		{"Maintain variations", "KEEP", "MAINTAIN"},
		{"Unknown", "UNKNOWN", "MAINTAIN"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := NormalizeRecommendation(tt.action)
			if result != tt.expected {
				t.Errorf("NormalizeRecommendation(%v) = %v, want %v", tt.action, result, tt.expected)
			}
		})
	}
}

func TestGetPeriodDays(t *testing.T) {
	startDate := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2026, 5, 31, 0, 0, 0, 0, time.UTC)

	result := GetPeriodDays(startDate, endDate)

	if result != 31 {
		t.Errorf("GetPeriodDays() = %v, want 31", result)
	}
}

func TestIsNearPeriodEnd(t *testing.T) {
	tests := []struct {
		name          string
		remainingDays int
		totalDays     int
		expected      bool
	}{
		{"Near end", 3, 20, true},
		{"Not near end", 10, 20, false},
		{"Zero total days", 5, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsNearPeriodEnd(tt.remainingDays, tt.totalDays)
			if result != tt.expected {
				t.Errorf("IsNearPeriodEnd(%v, %v) = %v, want %v", tt.remainingDays, tt.totalDays, result, tt.expected)
			}
		})
	}
}
