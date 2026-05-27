package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"pacing-service/src/dto"
	"pacing-service/src/services"
)

type CampaignController struct {
	service *services.CampaignService
}

func NewCampaignController(service *services.CampaignService) *CampaignController {
	return &CampaignController{service: service}
}

func (c *CampaignController) Create(ctx *gin.Context) {
	var req dto.CampaignCreateDTO
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid request", Message: err.Error()})
		return
	}

	campaign, err := c.service.CreateCampaign(&req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to create campaign", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, dto.SuccessResponseDTO{Message: "Campaign created successfully", Data: campaign})
}

func (c *CampaignController) Get(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid campaign ID"})
		return
	}

	campaign, err := c.service.GetCampaign(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, dto.ErrorResponseDTO{Error: "Campaign not found", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, campaign)
}

func (c *CampaignController) GetAll(ctx *gin.Context) {
	campaigns, err := c.service.GetAllCampaigns()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to get campaigns", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, campaigns)
}

func (c *CampaignController) Update(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid campaign ID"})
		return
	}

	var req dto.CampaignUpdateDTO
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid request", Message: err.Error()})
		return
	}

	campaign, err := c.service.UpdateCampaign(id, &req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to update campaign", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponseDTO{Message: "Campaign updated successfully", Data: campaign})
}

func (c *CampaignController) Delete(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid campaign ID"})
		return
	}

	if err := c.service.DeleteCampaign(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponseDTO{Error: "Failed to delete campaign", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponseDTO{Message: "Campaign deleted successfully"})
}

func (c *CampaignController) GetStatus(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponseDTO{Error: "Invalid campaign ID"})
		return
	}

	status, err := c.service.GetCampaignStatus(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, dto.ErrorResponseDTO{Error: "Campaign not found", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"campaign_id": id, "status": status})
}
