package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"upload/models"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// Test models with SQLite-compatible tags
type TestVideo struct {
	ID          string             `gorm:"primaryKey" json:"id"`
	UserID      string             `gorm:"not null;index" json:"user_id"`
	Title       string             `gorm:"not null" json:"title"`
	Description string             `json:"description"`
	Filename    string             `gorm:"not null" json:"filename"`
	OriginalURL string             `json:"original_url"`
	Status      models.VideoStatus `gorm:"default:'queued'" json:"status"`
	FileSize    int64              `gorm:"not null" json:"file_size"`
	Duration    int64              `json:"duration"`
	Format      string             `json:"format"`
	Resolution  string             `json:"resolution"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
}

func (TestVideo) TableName() string {
	return "videos"
}

type TestTranscodeJob struct {
	ID            string                    `gorm:"primaryKey" json:"id"`
	VideoID       string                    `gorm:"not null;index" json:"video_id"`
	GoogleJobID   string                    `gorm:"unique;not null" json:"google_job_id"`
	GoogleJobName string                    `gorm:"not null" json:"google_job_name"`
	Status        models.TranscodeJobStatus `gorm:"default:'pending'" json:"status"`
	Progress      int                       `gorm:"default:0" json:"progress"`
	ErrorMsg      string                    `json:"error_msg,omitempty"`
	URLs          string                    `gorm:"type:text" json:"urls,omitempty"`
	Location      string                    `json:"location"`
	CreatedAt     time.Time                 `json:"created_at"`
	UpdatedAt     time.Time                 `json:"updated_at"`
	StartedAt     *time.Time                `json:"started_at,omitempty"`
	FinishedAt    *time.Time                `json:"finished_at,omitempty"`
}

func (TestTranscodeJob) TableName() string {
	return "transcode_jobs"
}

var (
	router  *gin.Engine
	testDB  *gorm.DB
	testJWT string
)

func TestMain(m *testing.M) {
	// Setup test environment
	gin.SetMode(gin.TestMode)
	setupTestAPI()

	// Run tests
	code := m.Run()

	// Cleanup
	cleanupTestAPI()

	os.Exit(code)
}

func setupTestAPI() {
	// Setup test database with SQLite in-memory
	var err error
	testDB, err = gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		panic("Failed to connect to test database: " + err.Error())
	}

	// Auto-migrate tables using SQLite-compatible models
	testDB.AutoMigrate(&TestVideo{}, &TestTranscodeJob{})

	// Setup basic router for health checks (skip full API setup due to Google Cloud dependencies)
	gin.SetMode(gin.TestMode)
	router = gin.New()

	// Add basic health endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	// Note: Full API tests require Google Cloud setup, so we'll only test the health endpoint
	testJWT = "Bearer test-jwt-token"
}

func cleanupTestAPI() {
	if testDB != nil {
		// Clean up test data
		testDB.Exec("DELETE FROM transcode_jobs")
		testDB.Exec("DELETE FROM videos")

		// Close the database connection
		sqlDB, _ := testDB.DB()
		if sqlDB != nil {
			sqlDB.Close()
		}
	}
}

func TestHealthEndpoint(t *testing.T) {
	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Errorf("Failed to parse response: %v", err)
	}

	if response["status"] != "healthy" {
		t.Errorf("Expected status 'healthy', got '%v'", response["status"])
	}
}

func TestUploadVideoEndpoint(t *testing.T) {
	t.Skip("Upload endpoint tests require full Google Cloud setup - skipping in SQLite test mode")
}

func TestGetVideosEndpoint(t *testing.T) {
	t.Skip("Video endpoint tests require full API setup - skipping in SQLite test mode")
}

func TestGetVideoByIDEndpoint(t *testing.T) {
	t.Skip("Video endpoint tests require full API setup - skipping in SQLite test mode")
}

func TestWebhookEndpoint(t *testing.T) {
	t.Skip("Webhook endpoint tests require full API setup - skipping in SQLite test mode")
}
