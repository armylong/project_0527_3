package controllers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"pacing-service/src/dto"
	"pacing-service/src/services"
)

type DailySummaryController struct {
	service *services.DailySummaryService
}

func NewDailySummaryController(service *services.DailySummaryService) *DailySummaryController {
	return &DailySummaryController{service: service}
}

func (c *DailySummaryController) Generate(ctx *gin.Context) {
	idStr := ctx.Param("campaign_id")
	campaignID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid campaign ID"})
		return
	}

	dateStr := ctx.DefaultQuery("date", time.Now().Format("2006-01-02"))
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid date format. Use YYYY-MM-DD"})
		return
	}

	summary, err := c.service.GenerateDailySummary(campaignID, date)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to generate daily summary", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, summary)
}

func (c *DailySummaryController) GenerateAll(ctx *gin.Context) {
	dateStr := ctx.DefaultQuery("date", time.Now().Format("2006-01-02"))
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid date format. Use YYYY-MM-DD"})
		return
	}

	count, err := c.service.GenerateAllDailySummaries(date)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to generate daily summaries", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponseDTO{Message: "Daily summaries generated", Data: gin.H{"count": count}})
}

func (c *DailySummaryController) Get(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid summary ID"})
		return
	}

	summary, err := c.service.GetSummary(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, dto.ErrorResponseDTO{Error: "Daily summary not found", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, summary)
}

func (c *DailySummaryController) GetByCampaign(ctx *gin.Context) {
	idStr := ctx.Param("campaign_id")
	campaignID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid campaign ID"})
		return
	}

	limitStr := ctx.DefaultQuery("limit", "30")
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		limit = 30
	}

	summaries, err := c.service.GetSummariesByCampaign(campaignID, limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to get summaries", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, summaries)
}

func (c *DailySummaryController) GetByDateRange(ctx *gin.Context) {
	var query dto.DailySummaryQueryDTO
	if err := ctx.ShouldBindQuery(&query); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid query parameters", Message: err.Error()})
		return
	}

	summaries, err := c.service.GetSummariesByDateRange(&query)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to get summaries", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, summaries)
}

func (c *DailySummaryController) GetLatest(ctx *gin.Context) {
	idStr := ctx.Param("campaign_id")
	campaignID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid campaign ID"})
		return
	}

	summary, err := c.service.GetLatestSummary(campaignID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to get latest summary", Message: err.Error()})
		return
	}

	if summary == nil {
		ctx.JSON(http.StatusNotFound, dto.ErrorResponseDTO{Error: "No summary found"})
		return
	}

	ctx.JSON(http.StatusOK, summary)
}

func (c *DailySummaryController) GetReport(ctx *gin.Context) {
	idStr := ctx.Param("campaign_id")
	campaignID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid campaign ID"})
		return
	}

	report, err := c.service.GetDailySummaryReport(campaignID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to get report", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, report)
}
