package main

import (
	"log"

	"pacing-service/src/api"
	"pacing-service/src/config"
	"pacing-service/src/controllers"
	"pacing-service/src/db"
	"pacing-service/src/repositories"
	"pacing-service/src/services"
)

func main() {
	cfg := config.Load()

	if err := db.InitDB(cfg.DBPath); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.CloseDB()

	database := db.GetDB()

	campaignRepo := repositories.NewCampaignRepository(database)
	budgetPeriodRepo := repositories.NewBudgetPeriodRepository(database)
	spendRecordRepo := repositories.NewSpendRecordRepository(database)
	conversionRecordRepo := repositories.NewConversionRecordRepository(database)
	creativeStatusRepo := repositories.NewCreativeStatusRepository(database)
	pacingRuleRepo := repositories.NewPacingRuleRepository(database)
	pacingRecommendationRepo := repositories.NewPacingRecommendationRepository(database)
	dailySummaryRepo := repositories.NewDailySummaryRepository(database)

	campaignService := services.NewCampaignService(campaignRepo)
	budgetPeriodService := services.NewBudgetPeriodService(budgetPeriodRepo, campaignRepo)
	spendRecordService := services.NewSpendRecordService(spendRecordRepo, campaignRepo)
	conversionRecordService := services.NewConversionRecordService(conversionRecordRepo, campaignRepo)
	creativeStatusService := services.NewCreativeStatusService(creativeStatusRepo, campaignRepo)
	pacingService := services.NewPacingService(
		campaignRepo,
		spendRecordRepo,
		conversionRecordRepo,
		creativeStatusRepo,
		pacingRuleRepo,
		pacingRecommendationRepo,
		dailySummaryRepo,
	)
	dailySummaryService := services.NewDailySummaryService(
		campaignRepo,
		spendRecordRepo,
		conversionRecordRepo,
		dailySummaryRepo,
		pacingService,
	)

	campaignController := controllers.NewCampaignController(campaignService)
	budgetPeriodController := controllers.NewBudgetPeriodController(budgetPeriodService)
	spendRecordController := controllers.NewSpendRecordController(spendRecordService)
	conversionRecordController := controllers.NewConversionRecordController(conversionRecordService)
	creativeStatusController := controllers.NewCreativeStatusController(creativeStatusService)
	pacingController := controllers.NewPacingController(pacingService)
	dailySummaryController := controllers.NewDailySummaryController(dailySummaryService)

	router := api.NewRouter(
		campaignController,
		budgetPeriodController,
		spendRecordController,
		conversionRecordController,
		creativeStatusController,
		pacingController,
		dailySummaryController,
	)

	engine := router.SetupRoutes()

	log.Printf("Starting server on port %s...", cfg.ServerPort)
	if err := engine.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
