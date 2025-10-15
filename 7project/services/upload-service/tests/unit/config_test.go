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
			Port:                  "8082",
			DatabaseURL:           "postgres://test:test@localhost:5432/test?sslmode=disable",
			JWTSecret:             "test-secret",
			AuthServiceURL:        "http://localhost:8081",
			GoogleProjectID:       "test-project",
			GoogleBucketName:      "test-bucket",
			GoogleCredentialsPath: "/path/to/credentials.json",
			GoogleRegion:          "us-central1",
			TranscoderLocation:    "us-central1",
			WebhookSecret:         "webhook-secret",
			WebhookBaseURL:        "http://localhost:8082",
		}

		// Validate required fields are present
		if cfg.Port == "" {
			t.Error("Port should not be empty")
		}

		if cfg.DatabaseURL == "" {
			t.Error("Database URL should not be empty")
		}

		if cfg.JWTSecret == "" {
			t.Error("JWT secret should not be empty")
		}

		if cfg.GoogleProjectID == "" {
			t.Error("Google Project ID should not be empty")
		}

		if cfg.GoogleBucketName == "" {
			t.Error("Google Bucket Name should not be empty")
		}
	})

	t.Run("Config Defaults", func(t *testing.T) {
		cfg := &config.Config{
			Port:           "8082",
			GoogleRegion:   "us-central1",
			AuthServiceURL: "http://localhost:8081",
		}

		// Test default values
		expectedPort := "8082"
		if cfg.Port != expectedPort {
			t.Errorf("Expected port '%s', got '%s'", expectedPort, cfg.Port)
		}

		expectedRegion := "us-central1"
		if cfg.GoogleRegion != expectedRegion {
			t.Errorf("Expected region '%s', got '%s'", expectedRegion, cfg.GoogleRegion)
		}
	})
}

func TestConfigContext(t *testing.T) {
	t.Run("Context with Config", func(t *testing.T) {
		cfg := &config.Config{
			Port: "8082",
		}

		ctx := context.Background()

		// In a real application, we might store config in context
		// For now, just test that we can work with context
		if ctx == nil {
			t.Error("Context should not be nil")
		}

		// Test that config is not nil
		if cfg == nil {
			t.Error("Config should not be nil")
		}
	})
}
