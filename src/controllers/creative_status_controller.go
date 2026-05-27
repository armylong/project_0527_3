package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"pacing-service/src/dto"
	"pacing-service/src/services"
)

type CreativeStatusController struct {
	service *services.CreativeStatusService
}

func NewCreativeStatusController(service *services.CreativeStatusService) *CreativeStatusController {
	return &CreativeStatusController{service: service}
}

func (c *CreativeStatusController) Create(ctx *gin.Context) {
	var req dto.CreativeStatusDTO
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid request", Message: err.Error()})
		return
	}

	status, err := c.service.CreateCreativeStatus(&req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to create creative status", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, dto.SuccessResponseDTO{Message: "Creative status created successfully", Data: status})
}

func (c *CreativeStatusController) Get(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid creative status ID"})
		return
	}

	status, err := c.service.GetCreativeStatus(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, dto.ErrorResponseDTO{Error: "Creative status not found", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, status)
}

func (c *CreativeStatusController) GetByCampaign(ctx *gin.Context) {
	campaignIDStr := ctx.Param("campaign_id")
	campaignID, err := strconv.ParseInt(campaignIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid campaign ID"})
		return
	}

	statuses, err := c.service.GetCreativeStatusesByCampaign(campaignID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to get creative statuses", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, statuses)
}

func (c *CreativeStatusController) GetActiveCreatives(ctx *gin.Context) {
	campaignIDStr := ctx.Param("campaign_id")
	campaignID, err := strconv.ParseInt(campaignIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid campaign ID"})
		return
	}

	statuses, err := c.service.GetActiveCreatives(campaignID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to get active creatives", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, statuses)
}

func (c *CreativeStatusController) GetCreativeCount(ctx *gin.Context) {
	campaignIDStr := ctx.Param("campaign_id")
	campaignID, err := strconv.ParseInt(campaignIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid campaign ID"})
		return
	}

	total, active, err := c.service.GetCreativeCount(campaignID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to get creative count", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"campaign_id": campaignID, "total_creatives": total, "active_creatives": active})
}

func (c *CreativeStatusController) Update(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid creative status ID"})
		return
	}

	var req dto.CreativeStatusDTO
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid request", Message: err.Error()})
		return
	}

	status, err := c.service.UpdateCreativeStatus(id, &req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to update creative status", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponseDTO{Message: "Creative status updated successfully", Data: status})
}

func (c *CreativeStatusController) Delete(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid creative status ID"})
		return
	}

	if err := c.service.DeleteCreativeStatus(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to delete creative status", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponseDTO{Message: "Creative status deleted successfully"})
}
