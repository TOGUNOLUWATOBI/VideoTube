package integration

import (
	"auth/api"
	"auth/models"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupIntegrationRouter() (*gin.Engine, *gorm.DB) {
	gin.SetMode(gin.TestMode)
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	db.AutoMigrate(&models.User{})
	r := api.SetupRouter(db, "testsecret")
	return r, db
}

func TestSignUpAndLoginIntegration(t *testing.T) {
	r, _ := setupIntegrationRouter()
	body := `{"username":"intuser","email":"int@example.com","password":"password123"}`
	req := httptest.NewRequest("POST", "/api/v1/auth/signup", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", w.Code)
	}
	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["user_id"] == nil {
		t.Error("expected user_id in response")
	}
	// Now login
	loginBody := `{"email":"int@example.com","password":"password123"}`
	loginReq := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")
	loginW := httptest.NewRecorder()
	r.ServeHTTP(loginW, loginReq)
	if loginW.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", loginW.Code)
	}
	var loginResp map[string]interface{}
	json.Unmarshal(loginW.Body.Bytes(), &loginResp)
	if loginResp["access_token"] == nil {
		t.Error("expected access_token in response")
	}
}
