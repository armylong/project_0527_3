package http

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"pacing-service/src/api"
	"pacing-service/src/controllers"
	"pacing-service/src/db"
	"pacing-service/src/repositories"
	"pacing-service/src/services"
)

var testServer *httptest.Server

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)

	os.MkdirAll("./test_data", 0755)
	os.Remove("./test_data/pacing_test.db")

	if err := db.InitDB("./test_data/pacing_test.db"); err != nil {
		fmt.Printf("Failed to initialize database: %v\n", err)
		os.Exit(1)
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
	testServer = httptest.NewServer(engine)

	code := m.Run()

	testServer.Close()
	os.RemoveAll("./test_data")

	os.Exit(code)
}

func TestHTTPCampaignLifecycle(t *testing.T) {
	campaignName := "HTTP Test Campaign"
	budget := 15000.0
	targetCPA := 45.0

	createJSON := fmt.Sprintf(`{
		"name": "%s",
		"budget": %.2f,
		"target_cpa": %.2f,
		"status": "active",
		"start_date": "2026-05-01T00:00:00Z",
		"end_date": "2026-05-31T00:00:00Z"
	}`, campaignName, budget, targetCPA)

	resp, err := http.Post(testServer.URL+"/campaigns", "application/json", strings.NewReader(createJSON))
	if err != nil {
		t.Fatalf("Failed to create campaign: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("Expected status 201, got %d. Body: %s", resp.StatusCode, string(body))
	}

	body, _ := io.ReadAll(resp.Body)
	var createResult map[string]interface{}
	json.Unmarshal(body, &createResult)

	data := createResult["data"].(map[string]interface{})
	campaignID := int(data["id"].(float64))

	getResp, err := http.Get(fmt.Sprintf("%s/campaigns/%d", testServer.URL, campaignID))
	if err != nil {
		t.Fatalf("Failed to get campaign: %v", err)
	}
	defer getResp.Body.Close()

	if getResp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", getResp.StatusCode)
	}

	getBody, _ := io.ReadAll(getResp.Body)
	var getResult map[string]interface{}
	json.Unmarshal(getBody, &getResult)

	if getResult["name"] != campaignName {
		t.Errorf("Expected name %s, got %s", campaignName, getResult["name"])
	}

	if getResult["budget"] != budget {
		t.Errorf("Expected budget %.2f, got %.2f", budget, getResult["budget"])
	}
}

func TestHTTPPacingEvaluateEndpoint(t *testing.T) {
	createJSON := `{
		"name": "Pacing HTTP Test",
		"budget": 20000,
		"target_cpa": 55,
		"status": "active",
		"start_date": "2026-05-01T00:00:00Z",
		"end_date": "2026-06-30T00:00:00Z"
	}`

	resp, err := http.Post(testServer.URL+"/campaigns", "application/json", strings.NewReader(createJSON))
	if err != nil {
		t.Fatalf("Failed to create campaign: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var createResult map[string]interface{}
	json.Unmarshal(body, &createResult)
	data := createResult["data"].(map[string]interface{})
	campaignID := int(data["id"].(float64))

	evalResp, err := http.Get(fmt.Sprintf("%s/pacing/evaluate/%d", testServer.URL, campaignID))
	if err != nil {
		t.Fatalf("Failed to evaluate pacing: %v", err)
	}
	defer evalResp.Body.Close()

	if evalResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(evalResp.Body)
		t.Fatalf("Expected status 200, got %d. Body: %s", evalResp.StatusCode, string(body))
	}

	evalBody, _ := io.ReadAll(evalResp.Body)
	var evalResult map[string]interface{}
	json.Unmarshal(evalBody, &evalResult)

	if evalResult["action"] == nil {
		t.Error("Expected action in evaluation response")
	}

	if evalResult["recommendation"] == nil {
		t.Error("Expected recommendation in evaluation response")
	}
}

func TestHTTPDailySummaryQuery(t *testing.T) {
	createJSON := `{
		"name": "Summary Query Test",
		"budget": 10000,
		"target_cpa": 50,
		"status": "active",
		"start_date": "2026-05-01T00:00:00Z",
		"end_date": "2026-05-31T00:00:00Z"
	}`

	resp, err := http.Post(testServer.URL+"/campaigns", "application/json", strings.NewReader(createJSON))
	if err != nil {
		t.Fatalf("Failed to create campaign: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var createResult map[string]interface{}
	json.Unmarshal(body, &createResult)
	data := createResult["data"].(map[string]interface{})
	campaignID := int(data["id"].(float64))

	genResp, err := http.Post(fmt.Sprintf("%s/summaries/daily/%d?date=2026-05-15", testServer.URL, campaignID), "application/json", nil)
	if err != nil {
		t.Fatalf("Failed to generate daily summary: %v", err)
	}
	defer genResp.Body.Close()

	if genResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(genResp.Body)
		t.Fatalf("Expected status 200, got %d. Body: %s", genResp.StatusCode, string(body))
	}

	queryResp, err := http.Get(fmt.Sprintf("%s/summaries/daily/campaign/%d?limit=10", testServer.URL, campaignID))
	if err != nil {
		t.Fatalf("Failed to query summaries: %v", err)
	}
	defer queryResp.Body.Close()

	if queryResp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", queryResp.StatusCode)
	}
}

func TestHTTPBatchImport(t *testing.T) {
	campaignJSON := `{
		"name": "Batch Import Test",
		"budget": 50000,
		"target_cpa": 40,
		"status": "active",
		"start_date": "2026-05-01T00:00:00Z",
		"end_date": "2026-05-31T00:00:00Z"
	}`

	resp, err := http.Post(testServer.URL+"/campaigns", "application/json", strings.NewReader(campaignJSON))
	if err != nil {
		t.Fatalf("Failed to create campaign: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var createResult map[string]interface{}
	json.Unmarshal(body, &createResult)
	data := createResult["data"].(map[string]interface{})
	campaignID := int(data["id"].(float64))

	batchJSON := fmt.Sprintf(`{
		"records": [
			{"campaign_id": %d, "date": "2026-05-10T00:00:00Z", "amount": 1000, "description": "Day 1"},
			{"campaign_id": %d, "date": "2026-05-11T00:00:00Z", "amount": 1200, "description": "Day 2"},
			{"campaign_id": %d, "date": "2026-05-12T00:00:00Z", "amount": 1100, "description": "Day 3"}
		]
	}`, campaignID, campaignID, campaignID)

	batchResp, err := http.Post(testServer.URL+"/spend-records/batch", "application/json", strings.NewReader(batchJSON))
	if err != nil {
		t.Fatalf("Failed to batch import: %v", err)
	}
	defer batchResp.Body.Close()

	if batchResp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(batchResp.Body)
		t.Fatalf("Expected status 201, got %d. Body: %s", batchResp.StatusCode, string(body))
	}
}

func TestHTTPErrorHandlingResponse(t *testing.T) {
	req, _ := http.NewRequest("GET", testServer.URL+"/campaigns/99999", nil)
	notFoundResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}
	defer notFoundResp.Body.Close()

	body, _ := io.ReadAll(notFoundResp.Body)
	var result map[string]interface{}
	json.Unmarshal(body, &result)

	if result["error"] == "" {
		t.Error("Expected error field in response")
	}
}
