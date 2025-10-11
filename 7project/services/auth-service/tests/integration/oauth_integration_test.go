package integration

import (
	"auth/api"
	"net/http"
	"net/http/httptest"
	"testing"
	"os"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupOAuthIntegrationRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)

	// Set ALL required environment variables for the test
	os.Setenv("DATABASE_URL", "file::memory:?cache=shared") // Good for in-memory SQLite
	os.Setenv("JWT_SECRET", "a-secret-for-testing")
	os.Setenv("GOOGLE_CLIENT_ID", "dummy")
	os.Setenv("GOOGLE_CLIENT_SECRET", "dummy")
	os.Setenv("GOOGLE_REDIRECT_URL", "http://localhost/google/callback")
	os.Setenv("MICROSOFT_CLIENT_ID", "dummy")
	os.Setenv("MICROSOFT_CLIENT_SECRET", "dummy")
	os.Setenv("MICROSOFT_REDIRECT_URL", "http://localhost/microsoft/callback")

	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	r := api.SetupRouter(db, "testsecret")
	return r
}

func TestGoogleLoginRedirect(t *testing.T) {
	r := setupOAuthIntegrationRouter()
	req := httptest.NewRequest("GET", "/api/v1/auth/google/login", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusTemporaryRedirect {
		t.Fatalf("expected 307, got %d", w.Code)
	}
}

func TestMicrosoftLoginRedirect(t *testing.T) {
	r := setupOAuthIntegrationRouter()
	req := httptest.NewRequest("GET", "/api/v1/auth/microsoft/login", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusTemporaryRedirect {
		t.Fatalf("expected 307, got %d", w.Code)
	}
}
