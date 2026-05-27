package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"webhook-replay-api/src/api"
	"webhook-replay-api/src/config"
	"webhook-replay-api/src/db"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

func setupTestApp() *fiber.App {
	cfg := config.Load()
	cfg.DatabasePath = "./data/test_webhook.db"

	db.Initialize(cfg)

	app := fiber.New()
	api.SetupRoutes(app)

	return app
}

func TestHealthCheck(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("GET", "/health", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestRootEndpoint(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("GET", "/", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestListApps(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("GET", "/api/v1/apps", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestListSubscriptions(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("GET", "/api/v1/subscriptions", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestListEvents(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("GET", "/api/v1/events", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestListReplayJobs(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("GET", "/api/v1/replay/jobs", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestBuildReplayJobs(t *testing.T) {
	app := setupTestApp()

	body := map[string]interface{}{
		"event_ids": []string{},
		"priority":  10,
	}
	jsonBody, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/api/v1/replay/jobs/build", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}

func TestQueryFailures(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("GET", "/api/v1/reports/failures?app_id=app_a1b2c3d4", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestListReports(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("GET", "/api/v1/reports", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestListRetryPolicies(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("GET", "/api/v1/retry-policies", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestListSignatureChecks(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("GET", "/api/v1/signature-checks", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestInvalidRoute(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("GET", "/api/v1/invalid", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}
