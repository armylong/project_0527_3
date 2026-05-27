package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"pacing-service/src/dto"
	"pacing-service/src/services"
)

type ConversionRecordController struct {
	service *services.ConversionRecordService
}

func NewConversionRecordController(service *services.ConversionRecordService) *ConversionRecordController {
	return &ConversionRecordController{service: service}
}

func (c *ConversionRecordController) Import(ctx *gin.Context) {
	var req dto.ConversionRecordCreateDTO
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid request", Message: err.Error()})
		return
	}

	record, err := c.service.ImportConversionRecord(&req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to import conversion record", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, dto.SuccessResponseDTO{Message: "Conversion record imported successfully", Data: record})
}

func (c *ConversionRecordController) ImportBatch(ctx *gin.Context) {
	var req dto.ConversionRecordBatchDTO
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid request", Message: err.Error()})
		return
	}

	count, err := c.service.ImportConversionRecordsBatch(&req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to import conversion records", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, dto.SuccessResponseDTO{Message: "Conversion records imported successfully", Data: gin.H{"count": count}})
}

func (c *ConversionRecordController) Get(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid conversion record ID"})
		return
	}

	record, err := c.service.GetConversionRecord(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, dto.ErrorResponseDTO{Error: "Conversion record not found", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, record)
}

func (c *ConversionRecordController) GetByCampaign(ctx *gin.Context) {
	campaignIDStr := ctx.Param("campaign_id")
	campaignID, err := strconv.ParseInt(campaignIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid campaign ID"})
		return
	}

	records, err := c.service.GetConversionRecordsByCampaign(campaignID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to get conversion records", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, records)
}

func (c *ConversionRecordController) GetTotalConversions(ctx *gin.Context) {
	campaignIDStr := ctx.Param("campaign_id")
	campaignID, err := strconv.ParseInt(campaignIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid campaign ID"})
		return
	}

	total, err := c.service.GetTotalConversions(campaignID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to get total conversions", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"campaign_id": campaignID, "total_conversions": total})
}

func (c *ConversionRecordController) Delete(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid conversion record ID"})
		return
	}

	if err := c.service.DeleteConversionRecord(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to delete conversion record", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponseDTO{Message: "Conversion record deleted successfully"})
}
