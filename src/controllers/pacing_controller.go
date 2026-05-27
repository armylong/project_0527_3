package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"pacing-service/src/dto"
	"pacing-service/src/services"
)

type PacingController struct {
	service *services.PacingService
}

func NewPacingController(service *services.PacingService) *PacingController {
	return &PacingController{service: service}
}

func (c *PacingController) Evaluate(ctx *gin.Context) {
	idStr := ctx.Param("campaign_id")
	campaignID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid campaign ID"})
		return
	}

	result, err := c.service.EvaluatePacing(campaignID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to evaluate pacing", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *PacingController) GetRecommendations(ctx *gin.Context) {
	idStr := ctx.Param("campaign_id")
	campaignID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid campaign ID"})
		return
	}

	limitStr := ctx.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		limit = 10
	}

	recommendations, err := c.service.GetRecommendations(campaignID, limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to get recommendations", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, recommendations)
}

func (c *PacingController) GetLatestRecommendation(ctx *gin.Context) {
	idStr := ctx.Param("campaign_id")
	campaignID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid campaign ID"})
		return
	}

	recommendation, err := c.service.GetLatestRecommendation(campaignID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to get latest recommendation", Message: err.Error()})
		return
	}

	if recommendation == nil {
		ctx.JSON(http.StatusNotFound, dto.ErrorResponseDTO{Error: "No recommendation found"})
		return
	}

	ctx.JSON(http.StatusOK, recommendation)
}

func (c *PacingController) GetAllRules(ctx *gin.Context) {
	rules, err := c.service.GetAllRules()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to get rules", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, rules)
}

func (c *PacingController) CreateRule(ctx *gin.Context) {
	var rule struct {
		Name       string  `json:"name" binding:"required"`
		RuleType   string  `json:"rule_type" binding:"required"`
		Condition  string  `json:"condition" binding:"required"`
		Threshold  float64 `json:"threshold" binding:"required"`
		Action     string  `json:"action" binding:"required"`
		Priority   int     `json:"priority"`
		Weight     float64 `json:"weight"`
		IsActive   bool    `json:"is_active"`
	}

	if err := ctx.ShouldBindJSON(&rule); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid request", Message: err.Error()})
		return
	}

	if rule.Weight == 0 {
		rule.Weight = 1.0
	}

	id, err := c.service.CreateRule(&struct {
		Name       string
		RuleType   string
		Condition  string
		Threshold  float64
		Action     string
		Priority   int
		Weight     float64
		IsActive   bool
	}{
		Name:      rule.Name,
		RuleType:  rule.RuleType,
		Condition: rule.Condition,
		Threshold: rule.Threshold,
		Action:    rule.Action,
		Priority:  rule.Priority,
		Weight:    rule.Weight,
		IsActive:  rule.IsActive,
	})

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to create rule", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, dto.SuccessResponseDTO{Message: "Rule created successfully", Data: gin.H{"id": id}})
}
