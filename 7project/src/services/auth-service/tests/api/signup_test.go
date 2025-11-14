package api

import (
	"auth/api"
	"auth/models"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupSignupApiRouter() (*gin.Engine, *gorm.DB) {
	gin.SetMode(gin.TestMode)

	// Unset GOOGLE_PROJECT_ID to force secrets package to use environment variables instead of GCP
	os.Setenv("GOOGLE_PROJECT_ID", "999")

	// Set required environment variables for tests
	os.Setenv("DATABASE_URL", "sqlite://:memory:")
	os.Setenv("JWT_SECRET", "test-jwt-secret")

	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	db.AutoMigrate(&models.User{})
	r := api.SetupRouter(db, "testsecret")
	return r, db
}

func TestSignUpApi_Success(t *testing.T) {
	r, _ := setupSignupApiRouter()

	body := `{"username":"newuser","email":"newuser@example.com","password":"password123"}`
	req := httptest.NewRequest("POST", "/api/v1/auth/signup", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d, body: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp["user_id"] == nil {
		t.Error("expected user_id in response")
	}

	if resp["message"] == nil {
		t.Error("expected message in response")
	}
}

func TestSignUpApi_InvalidEmail(t *testing.T) {
	r, _ := setupSignupApiRouter()

	body := `{"username":"newuser","email":"notanemail","password":"password123"}`
	req := httptest.NewRequest("POST", "/api/v1/auth/signup", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code == http.StatusCreated {
		t.Error("expected error for invalid email, got success")
	}
}

func TestSignUpApi_ShortPassword(t *testing.T) {
	r, _ := setupSignupApiRouter()

	body := `{"username":"newuser","email":"test@example.com","password":"short"}`
	req := httptest.NewRequest("POST", "/api/v1/auth/signup", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code == http.StatusCreated {
		t.Error("expected error for short password, got success")
	}
}

func TestSignUpApi_MissingFields(t *testing.T) {
	r, _ := setupSignupApiRouter()

	tests := []struct {
		name string
		body string
	}{
		{"missing username", `{"email":"test@example.com","password":"password123"}`},
		{"missing email", `{"username":"testuser","password":"password123"}`},
		{"missing password", `{"username":"testuser","email":"test@example.com"}`},
		{"empty body", `{}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/api/v1/auth/signup", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			if w.Code == http.StatusCreated {
				t.Errorf("expected error for %s, got success", tt.name)
			}
		})
	}
}

func TestSignUpApi_DuplicateEmail(t *testing.T) {
	r, db := setupSignupApiRouter()

	// Create first user
	user := models.User{
		Username: "existinguser",
		Email:    "existing@example.com",
	}
	user.SetPassword("password123")
	db.Create(&user)

	// Try to signup with same email
	body := `{"username":"newuser","email":"existing@example.com","password":"password123"}`
	req := httptest.NewRequest("POST", "/api/v1/auth/signup", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code == http.StatusCreated {
		t.Error("expected error for duplicate email, got success")
	}
}

func TestLoginApi_InvalidCredentials(t *testing.T) {
	r, db := setupSignupApiRouter()

	// Create user
	user := models.User{
		Username: "testuser",
		Email:    "test@example.com",
	}
	user.SetPassword("password123")
	db.Create(&user)

	// Try to login with wrong password
	body := `{"email":"test@example.com","password":"wrongpassword"}`
	req := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code == http.StatusOK {
		t.Error("expected error for wrong password, got success")
	}
}

func TestLoginApi_NonExistentUser(t *testing.T) {
	r, _ := setupSignupApiRouter()

	body := `{"email":"nonexistent@example.com","password":"password123"}`
	req := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code == http.StatusOK {
		t.Error("expected error for non-existent user, got success")
	}
}

func TestLoginApi_MissingFields(t *testing.T) {
	r, _ := setupSignupApiRouter()

	tests := []struct {
		name string
		body string
	}{
		{"missing email", `{"password":"password123"}`},
		{"missing password", `{"email":"test@example.com"}`},
		{"empty body", `{}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			if w.Code == http.StatusOK {
				t.Errorf("expected error for %s, got success", tt.name)
			}
		})
	}
}
