package api

import (
	"auth/api"
	"auth/models"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupSimpleTestRouter() (*gin.Engine, *gorm.DB) {
	gin.SetMode(gin.TestMode)
	// Set required environment variables
	os.Setenv("DATABASE_URL", "sqlite://memory")
	os.Setenv("JWT_SECRET", "testsecret")
	os.Setenv("FRONTEND_URL", "http://localhost:3000")
	
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	db.AutoMigrate(&models.TestUser{})
	
	// Create simple router without CORS for testing
	r := gin.Default()
	h := api.NewHandler(db, "testsecret")
	authRoutes := r.Group("/api/v1/auth")
	authRoutes.POST("/verify-email", h.VerifyEmail)
	authRoutes.POST("/forgot-password", h.ForgotPassword)
	authRoutes.POST("/reset-password", h.ResetPassword)
	
	return r, db
}

func TestVerifyEmail_Success(t *testing.T) {
	r, db := setupSimpleTestRouter()
	
	// Create user with verification token
	user := models.TestUser{
		Username:         "testuser",
		Email:           "test@example.com",
		EmailVerifyToken: "test-token-123",
	}
	db.Create(&user)

	body := `{"token":"test-token-123"}`
	req := httptest.NewRequest("POST", "/api/v1/auth/verify-email", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	// Check user is now verified
	var updatedUser models.TestUser
	db.Where("id = ?", user.ID).First(&updatedUser)
	if !updatedUser.EmailVerified {
		t.Error("expected user to be verified")
	}
	if updatedUser.EmailVerifyToken != "" {
		t.Error("expected verification token to be cleared")
	}
}

func TestForgotPassword_Success(t *testing.T) {
	r, db := setupSimpleTestRouter()
	
	// Create user
	user := models.TestUser{Username: "testuser", Email: "test@example.com"}
	user.SetPassword("password123")
	db.Create(&user)

	body := `{"email":"test@example.com"}`
	req := httptest.NewRequest("POST", "/api/v1/auth/forgot-password", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	// Check user has reset token
	var updatedUser models.TestUser
	db.Where("id = ?", user.ID).First(&updatedUser)
	if updatedUser.PasswordResetToken == "" {
		t.Error("expected password reset token to be set")
	}
}

func TestResetPassword_Success(t *testing.T) {
	r, db := setupSimpleTestRouter()
	
	// Create user with reset token
	user := models.TestUser{Username: "testuser", Email: "test@example.com"}
	user.SetPassword("oldpassword")
	user.GeneratePasswordResetToken()
	db.Create(&user)

	body := `{"token":"` + user.PasswordResetToken + `","password":"newpassword123"}`
	req := httptest.NewRequest("POST", "/api/v1/auth/reset-password", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	// Check password was changed
	var updatedUser models.TestUser
	db.Where("id = ?", user.ID).First(&updatedUser)
	if !updatedUser.CheckPassword("newpassword123") {
		t.Error("expected password to be updated")
	}
	if updatedUser.PasswordResetToken != "" {
		t.Error("expected reset token to be cleared")
	}
}
