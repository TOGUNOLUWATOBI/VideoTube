package unit

import (
	"context"
	"testing"

	"upload/config"
)

func TestConfig(t *testing.T) {
	t.Run("Config Structure", func(t *testing.T) {
		// Test with minimal config
		cfg := &config.Config{
			Port:               "8082",
			DatabaseURL:        "postgres://test:test@localhost:5432/test?sslmode=disable",
			JWTSecret:          "test-secret",
			AuthServiceURL:     "http://localhost:8081",
			GoogleProjectID:    "test-project",
			GoogleBucketName:   "test-bucket",
			GoogleRegion:       "us-central1",
			TranscoderLocation: "us-central1",
			MaxFileSize:        100 * 1024 * 1024, // 100MB
			AllowedFormats:     []string{".mp4", ".avi", ".mov"},
			UploadTimeout:      300, // 5 minutes
		}

		// Validate required fields are present
		if cfg.Port == "" {
			t.Error("Port should not be empty")
		}

		if cfg.DatabaseURL == "" {
			t.Error("DatabaseURL should not be empty")
		}

		if cfg.JWTSecret == "" {
			t.Error("JWTSecret should not be empty")
		}

		if cfg.GoogleProjectID == "" {
			t.Error("GoogleProjectID should not be empty")
		}

		if cfg.GoogleBucketName == "" {
			t.Error("GoogleBucketName should not be empty")
		}

		// Validate file upload config
		if cfg.MaxFileSize <= 0 {
			t.Error("MaxFileSize should be positive")
		}

		if len(cfg.AllowedFormats) == 0 {
			t.Error("AllowedFormats should not be empty")
		}
	})

	t.Run("Context Usage", func(t *testing.T) {
		// Test that context can be created for config operations
		ctx := context.Background()
		if ctx == nil {
			t.Error("Context should not be nil")
		}
	})
}
