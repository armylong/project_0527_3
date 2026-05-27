package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"pacing-service/src/dto"
	"pacing-service/src/services"
)

type SpendRecordController struct {
	service *services.SpendRecordService
}

func NewSpendRecordController(service *services.SpendRecordService) *SpendRecordController {
	return &SpendRecordController{service: service}
}

func (c *SpendRecordController) Import(ctx *gin.Context) {
	var req dto.SpendRecordCreateDTO
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid request", Message: err.Error()})
		return
	}

	record, err := c.service.ImportSpendRecord(&req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to import spend record", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, dto.SuccessResponseDTO{Message: "Spend record imported successfully", Data: record})
}

func (c *SpendRecordController) ImportBatch(ctx *gin.Context) {
	var req dto.SpendRecordBatchDTO
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid request", Message: err.Error()})
		return
	}

	count, err := c.service.ImportSpendRecordsBatch(&req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to import spend records", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, dto.SuccessResponseDTO{Message: "Spend records imported successfully", Data: gin.H{"count": count}})
}

func (c *SpendRecordController) Get(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid spend record ID"})
		return
	}

	record, err := c.service.GetSpendRecord(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, dto.ErrorResponseDTO{Error: "Spend record not found", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, record)
}

func (c *SpendRecordController) GetByCampaign(ctx *gin.Context) {
	campaignIDStr := ctx.Param("campaign_id")
	campaignID, err := strconv.ParseInt(campaignIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid campaign ID"})
		return
	}

	records, err := c.service.GetSpendRecordsByCampaign(campaignID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to get spend records", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, records)
}

func (c *SpendRecordController) GetTotalSpend(ctx *gin.Context) {
	campaignIDStr := ctx.Param("campaign_id")
	campaignID, err := strconv.ParseInt(campaignIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid campaign ID"})
		return
	}

	total, err := c.service.GetTotalSpend(campaignID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to get total spend", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"campaign_id": campaignID, "total_spend": total})
}

func (c *SpendRecordController) Delete(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid spend record ID"})
		return
	}

	if err := c.service.DeleteSpendRecord(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to delete spend record", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponseDTO{Message: "Spend record deleted successfully"})
}
