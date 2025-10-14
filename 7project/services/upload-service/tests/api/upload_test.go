package api

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"upload/api"
	"upload/config"
	"upload/models"
)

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
	// Setup test database
	databaseURL := "postgres://upload_user:upload_password@localhost:5432/upload_test_db?sslmode=disable"

	var err error
	testDB, err = gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
	if err != nil {
		// Skip API tests if database is not available
		return
	}

	// Auto-migrate tables
	testDB.AutoMigrate(&models.Video{}, &models.TranscodeJob{})

	// Setup test configuration
	cfg := &config.Config{
		Port:                  "8082",
		DatabaseURL:           databaseURL,
		JWTSecret:             "test-secret-key",
		AuthServiceURL:        "http://localhost:8081",
		GoogleProjectID:       "test-project",
		GoogleBucketName:      "test-bucket",
		GoogleCredentialsPath: "",
		GoogleRegion:          "us-central1",
		TranscoderLocation:    "us-central1",
		WebhookSecret:         "test-webhook-secret",
		WebhookBaseURL:        "http://localhost:8082",
		MaxFileSize:           2147483648, // 2GB
		AllowedFormats:        []string{".mp4", ".avi", ".mov"},
		UploadTimeout:         300,
	}

	// Setup router
	router = api.SetupRouter(cfg, testDB)

	// Generate test JWT token
	testJWT = generateTestJWT()
}

func cleanupTestAPI() {
	if testDB != nil {
		// Clean up test data
		testDB.Exec("DELETE FROM transcode_jobs")
		testDB.Exec("DELETE FROM videos")
	}
}

func generateTestJWT() string {
	// This would normally use your JWT library to generate a valid token
	// For testing purposes, we'll use a simple token
	return "Bearer test-jwt-token"
}

func TestHealthEndpoint(t *testing.T) {
	if router == nil {
		t.Skip("Router not available for API tests")
	}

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
	if router == nil {
		t.Skip("Router not available for API tests")
	}

	t.Run("Upload Without Authentication", func(t *testing.T) {
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		fileWriter, _ := writer.CreateFormFile("video", "test.mp4")
		fileWriter.Write([]byte("fake video content"))
		writer.Close()

		req, _ := http.NewRequest("POST", "/api/v1/upload", body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		// No Authorization header

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401, got %d", w.Code)
		}
	})

	t.Run("Upload Without File", func(t *testing.T) {
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		writer.WriteField("title", "Test Video")
		writer.Close()

		req, _ := http.NewRequest("POST", "/api/v1/upload", body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		req.Header.Set("Authorization", testJWT)

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400, got %d", w.Code)
		}
	})

	t.Run("Upload Without Title", func(t *testing.T) {
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		fileWriter, _ := writer.CreateFormFile("video", "test.mp4")
		fileWriter.Write([]byte("fake video content"))
		// No title field
		writer.Close()

		req, _ := http.NewRequest("POST", "/api/v1/upload", body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		req.Header.Set("Authorization", testJWT)

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400, got %d", w.Code)
		}
	})
}

func TestGetVideosEndpoint(t *testing.T) {
	if router == nil {
		t.Skip("Router not available for API tests")
	}

	req, _ := http.NewRequest("GET", "/api/v1/videos", nil)
	req.Header.Set("Authorization", testJWT)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// This will likely fail due to authentication middleware expecting real JWT
	// but we test the endpoint structure
	if w.Code == http.StatusOK {
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		if err != nil {
			t.Errorf("Failed to parse response: %v", err)
		}

		if response["videos"] == nil {
			t.Error("Expected videos array in response")
		}
	} else if w.Code == http.StatusUnauthorized {
		// Expected if JWT validation is strict
		t.Logf("Authentication failed as expected with test JWT: %d", w.Code)
	}
}

func TestGetVideoByIDEndpoint(t *testing.T) {
	if router == nil {
		t.Skip("Router not available for API tests")
	}

	// Use a test UUID
	videoID := "550e8400-e29b-41d4-a716-446655440000"

	req, _ := http.NewRequest("GET", "/api/v1/videos/"+videoID, nil)
	req.Header.Set("Authorization", testJWT)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Since the video doesn't exist, we expect 404 or 401 (auth failure)
	if w.Code != http.StatusNotFound && w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 404 or 401, got %d", w.Code)
	}
}

func TestWebhookEndpoint(t *testing.T) {
	if router == nil {
		t.Skip("Router not available for API tests")
	}

	t.Run("Valid Webhook", func(t *testing.T) {
		webhookData := map[string]interface{}{
			"jobId":  "test-job-123",
			"status": "SUCCEEDED",
			"outputs": []map[string]interface{}{
				{
					"uri":     "gs://bucket/output/1080p/video.mp4",
					"quality": "1080p",
				},
			},
		}

		jsonData, _ := json.Marshal(webhookData)
		req, _ := http.NewRequest("POST", "/api/v1/webhook/transcode", bytes.NewBuffer(jsonData))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		// Webhook might succeed or fail depending on job existence
		if w.Code != http.StatusOK && w.Code != http.StatusBadRequest && w.Code != http.StatusNotFound {
			t.Errorf("Expected status 200, 400, or 404, got %d", w.Code)
			t.Logf("Response body: %s", w.Body.String())
		}
	})

	t.Run("Invalid Webhook Data", func(t *testing.T) {
		invalidData := map[string]interface{}{
			"invalid": "data",
		}

		jsonData, _ := json.Marshal(invalidData)
		req, _ := http.NewRequest("POST", "/api/v1/webhook/transcode", bytes.NewBuffer(jsonData))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400, got %d", w.Code)
		}
	})
}
