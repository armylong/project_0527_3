package integration

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"

	"pacing-service/src/api"
	"pacing-service/src/controllers"
	"pacing-service/src/db"
	"pacing-service/src/repositories"
	"pacing-service/src/services"
)

var testRouter *gin.Engine

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)

	if err := db.InitDB("./test_data/pacing_test.db"); err != nil {
		fmt.Printf("Failed to initialize test database: %v\n", err)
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

	testRouter = router.SetupRoutes()

	code := m.Run()

	os.RemoveAll("./test_data")

	os.Exit(code)
}

func TestHealthEndpoint(t *testing.T) {
	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]string
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["status"] != "ok" {
		t.Errorf("Expected status 'ok', got '%s'", response["status"])
	}
}

func TestCreateCampaign(t *testing.T) {
	campaignJSON := `{
		"name": "Test Campaign",
		"budget": 10000,
		"target_cpa": 50,
		"status": "active",
		"start_date": "2026-05-01T00:00:00Z",
		"end_date": "2026-05-31T00:00:00Z"
	}`

	req, _ := http.NewRequest("POST", "/campaigns", bytes.NewBufferString(campaignJSON))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d. Body: %s", w.Code, w.Body.String())
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["message"] != "Campaign created successfully" {
		t.Errorf("Unexpected message: %v", response["message"])
	}
}

func TestGetCampaign(t *testing.T) {
	campaignJSON := `{
		"name": "Get Test Campaign",
		"budget": 5000,
		"target_cpa": 40,
		"status": "active",
		"start_date": "2026-05-01T00:00:00Z",
		"end_date": "2026-05-31T00:00:00Z"
	}`

	createReq, _ := http.NewRequest("POST", "/campaigns", bytes.NewBufferString(campaignJSON))
	createReq.Header.Set("Content-Type", "application/json")
	createW := httptest.NewRecorder()
	testRouter.ServeHTTP(createW, createReq)

	var createResponse map[string]interface{}
	json.Unmarshal(createW.Body.Bytes(), &createResponse)
	data := createResponse["data"].(map[string]interface{})
	campaignID := int(data["id"].(float64))

	req, _ := http.NewRequest("GET", fmt.Sprintf("/campaigns/%d", campaignID), nil)
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["name"] != "Get Test Campaign" {
		t.Errorf("Unexpected campaign name: %v", response["name"])
	}
}

func TestGetAllCampaigns(t *testing.T) {
	req, _ := http.NewRequest("GET", "/campaigns", nil)
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var campaigns []interface{}
	json.Unmarshal(w.Body.Bytes(), &campaigns)

	if len(campaigns) < 1 {
		t.Errorf("Expected at least 1 campaign, got %d", len(campaigns))
	}
}

func TestPacingEvaluate(t *testing.T) {
	campaignJSON := `{
		"name": "Pacing Test Campaign",
		"budget": 10000,
		"target_cpa": 50,
		"status": "active",
		"start_date": "2026-05-01T00:00:00Z",
		"end_date": "2026-05-31T00:00:00Z"
	}`

	createReq, _ := http.NewRequest("POST", "/campaigns", bytes.NewBufferString(campaignJSON))
	createReq.Header.Set("Content-Type", "application/json")
	createW := httptest.NewRecorder()
	testRouter.ServeHTTP(createW, createReq)

	var createResponse map[string]interface{}
	json.Unmarshal(createW.Body.Bytes(), &createResponse)
	data := createResponse["data"].(map[string]interface{})
	campaignID := int(data["id"].(float64))

	req, _ := http.NewRequest("GET", fmt.Sprintf("/pacing/evaluate/%d", campaignID), nil)
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d. Body: %s", w.Code, w.Body.String())
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["campaign_id"] == nil {
		t.Error("Expected campaign_id in response")
	}

	if response["recommendation"] == nil {
		t.Error("Expected recommendation in response")
	}
}

func TestImportSpendRecord(t *testing.T) {
	campaignJSON := `{
		"name": "Spend Test Campaign",
		"budget": 10000,
		"target_cpa": 50,
		"status": "active",
		"start_date": "2026-05-01T00:00:00Z",
		"end_date": "2026-05-31T00:00:00Z"
	}`

	createReq, _ := http.NewRequest("POST", "/campaigns", bytes.NewBufferString(campaignJSON))
	createReq.Header.Set("Content-Type", "application/json")
	createW := httptest.NewRecorder()
	testRouter.ServeHTTP(createW, createReq)

	var createResponse map[string]interface{}
	json.Unmarshal(createW.Body.Bytes(), &createResponse)
	data := createResponse["data"].(map[string]interface{})
	campaignID := int(data["id"].(float64))

	spendJSON := fmt.Sprintf(`{
		"campaign_id": %d,
		"date": "2026-05-15T00:00:00Z",
		"amount": 500.50,
		"description": "Test spend"
	}`, campaignID)

	req, _ := http.NewRequest("POST", "/spend-records", bytes.NewBufferString(spendJSON))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d. Body: %s", w.Code, w.Body.String())
	}
}

func TestImportConversionRecord(t *testing.T) {
	campaignJSON := `{
		"name": "Conversion Test Campaign",
		"budget": 10000,
		"target_cpa": 50,
		"status": "active",
		"start_date": "2026-05-01T00:00:00Z",
		"end_date": "2026-05-31T00:00:00Z"
	}`

	createReq, _ := http.NewRequest("POST", "/campaigns", bytes.NewBufferString(campaignJSON))
	createReq.Header.Set("Content-Type", "application/json")
	createW := httptest.NewRecorder()
	testRouter.ServeHTTP(createW, createReq)

	var createResponse map[string]interface{}
	json.Unmarshal(createW.Body.Bytes(), &createResponse)
	data := createResponse["data"].(map[string]interface{})
	campaignID := int(data["id"].(float64))

	conversionJSON := fmt.Sprintf(`{
		"campaign_id": %d,
		"date": "2026-05-15T00:00:00Z",
		"conversion_count": 10,
		"revenue": 500
	}`, campaignID)

	req, _ := http.NewRequest("POST", "/conversion-records", bytes.NewBufferString(conversionJSON))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d. Body: %s", w.Code, w.Body.String())
	}
}

func TestCreativeStatus(t *testing.T) {
	campaignJSON := `{
		"name": "Creative Test Campaign",
		"budget": 10000,
		"target_cpa": 50,
		"status": "active",
		"start_date": "2026-05-01T00:00:00Z",
		"end_date": "2026-05-31T00:00:00Z"
	}`

	createReq, _ := http.NewRequest("POST", "/campaigns", bytes.NewBufferString(campaignJSON))
	createReq.Header.Set("Content-Type", "application/json")
	createW := httptest.NewRecorder()
	testRouter.ServeHTTP(createW, createReq)

	var createResponse map[string]interface{}
	json.Unmarshal(createW.Body.Bytes(), &createResponse)
	data := createResponse["data"].(map[string]interface{})
	campaignID := int(data["id"].(float64))

	creativeJSON := fmt.Sprintf(`{
		"campaign_id": %d,
		"creative_id": "C-TEST-001",
		"status": "active",
		"impressions": 10000,
		"clicks": 300
	}`, campaignID)

	req, _ := http.NewRequest("POST", "/creative-statuses", bytes.NewBufferString(creativeJSON))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d. Body: %s", w.Code, w.Body.String())
	}
}

func TestGetAllRules(t *testing.T) {
	req, _ := http.NewRequest("GET", "/pacing/rules", nil)
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var rules []interface{}
	json.Unmarshal(w.Body.Bytes(), &rules)

	if len(rules) < 1 {
		t.Errorf("Expected at least 1 rule, got %d", len(rules))
	}
}

func TestNotFoundEndpoint(t *testing.T) {
	req, _ := http.NewRequest("GET", "/nonexistent", nil)
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", w.Code)
	}
}

func setupTestDB(t *testing.T) *sql.DB {
	if err := db.InitDB("./test_data/pacing_test.db"); err != nil {
		t.Skipf("Skipping test: failed to initialize database: %v", err)
	}
	return db.GetDB()
}
