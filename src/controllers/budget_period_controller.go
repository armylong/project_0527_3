package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"pacing-service/src/dto"
	"pacing-service/src/services"
)

type BudgetPeriodController struct {
	service *services.BudgetPeriodService
}

func NewBudgetPeriodController(service *services.BudgetPeriodService) *BudgetPeriodController {
	return &BudgetPeriodController{service: service}
}

func (c *BudgetPeriodController) Create(ctx *gin.Context) {
	var req dto.BudgetPeriodCreateDTO
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid request", Message: err.Error()})
		return
	}

	period, err := c.service.CreatePeriod(&req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to create budget period", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, dto.SuccessResponseDTO{Message: "Budget period created successfully", Data: period})
}

func (c *BudgetPeriodController) Get(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid budget period ID"})
		return
	}

	period, err := c.service.GetPeriod(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, dto.ErrorResponseDTO{Error: "Budget period not found", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, period)
}

func (c *BudgetPeriodController) GetByCampaign(ctx *gin.Context) {
	campaignIDStr := ctx.Param("campaign_id")
	campaignID, err := strconv.ParseInt(campaignIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid campaign ID"})
		return
	}

	periods, err := c.service.GetPeriodsByCampaign(campaignID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to get budget periods", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, periods)
}

func (c *BudgetPeriodController) GetCurrent(ctx *gin.Context) {
	campaignIDStr := ctx.Param("campaign_id")
	campaignID, err := strconv.ParseInt(campaignIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid campaign ID"})
		return
	}

	period, err := c.service.GetCurrentPeriod(campaignID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to get current period", Message: err.Error()})
		return
	}

	if period == nil {
		ctx.JSON(http.StatusNotFound, dto.ErrorResponseDTO{Error: "No current period found"})
		return
	}

	ctx.JSON(http.StatusOK, period)
}

func (c *BudgetPeriodController) Update(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid budget period ID"})
		return
	}

	var req dto.BudgetPeriodCreateDTO
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid request", Message: err.Error()})
		return
	}

	period, err := c.service.UpdatePeriod(id, &req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to update budget period", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponseDTO{Message: "Budget period updated successfully", Data: period})
}

func (c *BudgetPeriodController) Delete(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid budget period ID"})
		return
	}

	if err := c.service.DeletePeriod(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to delete budget period", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponseDTO{Message: "Budget period deleted successfully"})
}
