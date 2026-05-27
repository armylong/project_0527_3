package api

import (
	"github.com/gin-gonic/gin"

	"pacing-service/src/controllers"
)

type Router struct {
	engine               *gin.Engine
	campaignController   *controllers.CampaignController
	budgetPeriodController *controllers.BudgetPeriodController
	spendRecordController *controllers.SpendRecordController
	conversionRecordController *controllers.ConversionRecordController
	creativeStatusController *controllers.CreativeStatusController
	pacingController    *controllers.PacingController
	dailySummaryController *controllers.DailySummaryController
}

func NewRouter(
	campaignController *controllers.CampaignController,
	budgetPeriodController *controllers.BudgetPeriodController,
	spendRecordController *controllers.SpendRecordController,
	conversionRecordController *controllers.ConversionRecordController,
	creativeStatusController *controllers.CreativeStatusController,
	pacingController *controllers.PacingController,
	dailySummaryController *controllers.DailySummaryController,
) *Router {
	return &Router{
		engine:                     gin.Default(),
		campaignController:         campaignController,
		budgetPeriodController:    budgetPeriodController,
		spendRecordController:      spendRecordController,
		conversionRecordController: conversionRecordController,
		creativeStatusController:  creativeStatusController,
		pacingController:          pacingController,
		dailySummaryController:    dailySummaryController,
	}
}

func (r *Router) SetupRoutes() *gin.Engine {
	r.engine.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	campaigns := r.engine.Group("/campaigns")
	{
		campaigns.POST("", r.campaignController.Create)
		campaigns.GET("", r.campaignController.GetAll)
		campaigns.GET("/:id", r.campaignController.Get)
		campaigns.PUT("/:id", r.campaignController.Update)
		campaigns.DELETE("/:id", r.campaignController.Delete)
		campaigns.GET("/:id/status", r.campaignController.GetStatus)
	}

	budgetPeriods := r.engine.Group("/budget-periods")
	{
		budgetPeriods.POST("", r.budgetPeriodController.Create)
		budgetPeriods.GET("/:id", r.budgetPeriodController.Get)
		budgetPeriods.PUT("/:id", r.budgetPeriodController.Update)
		budgetPeriods.DELETE("/:id", r.budgetPeriodController.Delete)
		budgetPeriods.GET("/campaign/:campaign_id", r.budgetPeriodController.GetByCampaign)
		budgetPeriods.GET("/campaign/:campaign_id/current", r.budgetPeriodController.GetCurrent)
	}

	spendRecords := r.engine.Group("/spend-records")
	{
		spendRecords.POST("", r.spendRecordController.Import)
		spendRecords.POST("/batch", r.spendRecordController.ImportBatch)
		spendRecords.GET("/:id", r.spendRecordController.Get)
		spendRecords.DELETE("/:id", r.spendRecordController.Delete)
		spendRecords.GET("/campaign/:campaign_id", r.spendRecordController.GetByCampaign)
		spendRecords.GET("/campaign/:campaign_id/total", r.spendRecordController.GetTotalSpend)
	}

	conversionRecords := r.engine.Group("/conversion-records")
	{
		conversionRecords.POST("", r.conversionRecordController.Import)
		conversionRecords.POST("/batch", r.conversionRecordController.ImportBatch)
		conversionRecords.GET("/:id", r.conversionRecordController.Get)
		conversionRecords.DELETE("/:id", r.conversionRecordController.Delete)
		conversionRecords.GET("/campaign/:campaign_id", r.conversionRecordController.GetByCampaign)
		conversionRecords.GET("/campaign/:campaign_id/total", r.conversionRecordController.GetTotalConversions)
	}

	creativeStatuses := r.engine.Group("/creative-statuses")
	{
		creativeStatuses.POST("", r.creativeStatusController.Create)
		creativeStatuses.GET("/:id", r.creativeStatusController.Get)
		creativeStatuses.PUT("/:id", r.creativeStatusController.Update)
		creativeStatuses.DELETE("/:id", r.creativeStatusController.Delete)
		creativeStatuses.GET("/campaign/:campaign_id", r.creativeStatusController.GetByCampaign)
		creativeStatuses.GET("/campaign/:campaign_id/active", r.creativeStatusController.GetActiveCreatives)
		creativeStatuses.GET("/campaign/:campaign_id/count", r.creativeStatusController.GetCreativeCount)
	}

	pacing := r.engine.Group("/pacing")
	{
		pacing.GET("/evaluate/:campaign_id", r.pacingController.Evaluate)
		pacing.GET("/recommendations/:campaign_id", r.pacingController.GetRecommendations)
		pacing.GET("/recommendations/:campaign_id/latest", r.pacingController.GetLatestRecommendation)
		pacing.GET("/rules", r.pacingController.GetAllRules)
		pacing.POST("/rules", r.pacingController.CreateRule)
	}

	summaries := r.engine.Group("/summaries")
	{
		summaries.POST("/daily/:campaign_id", r.dailySummaryController.Generate)
		summaries.POST("/daily", r.dailySummaryController.GenerateAll)
		summaries.GET("/daily/:id", r.dailySummaryController.Get)
		summaries.GET("/daily/campaign/:campaign_id", r.dailySummaryController.GetByCampaign)
		summaries.GET("/daily/campaign/:campaign_id/latest", r.dailySummaryController.GetLatest)
		summaries.GET("/daily/campaign/:campaign_id/report", r.dailySummaryController.GetReport)
		summaries.GET("/daily/query", r.dailySummaryController.GetByDateRange)
	}

	return r.engine
}

func (r *Router) Run(addr string) error {
	return r.engine.Run(addr)
}
