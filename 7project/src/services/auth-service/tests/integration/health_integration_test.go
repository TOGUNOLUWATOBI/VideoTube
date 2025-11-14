package integration

import (
	"auth/api"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupHealthIntegrationRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	r := api.SetupRouter(db, "testsecret")
	return r
}

func TestHealthCheckIntegration(t *testing.T) {
	r := setupHealthIntegrationRouter()
	req := httptest.NewRequest("GET", "/api/v1/auth/healthz", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}
