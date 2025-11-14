package config

import (
	"errors"
	"os"
	"upload/secrets"
)

// Config holds the application's configuration.
type Config struct {
	Port           string
	DatabaseURL    string
	JWTSecret      string
	AuthServiceURL string

	// Google Cloud Configuration
	GoogleProjectID  string
	GoogleBucketName string
	GoogleRegion     string

	// Transcoding Configuration
	TranscoderLocation string

	// File Upload Configuration
	MaxFileSize    int64 // in bytes
	AllowedFormats []string
	UploadTimeout  int // in seconds
}

// Load reads configuration from Secret Manager (GCP) only.
// All secrets must be in GCP Secret Manager or GOOGLE_PROJECT_ID environment variable.
func Load() (*Config, error) {
	port := getEnvWithDefault("PORT", "8082")

	// Required secrets - will fail if not found
	databaseURL := secrets.GetSecret("upload-database-url", "DATABASE_URL", "")
	if databaseURL == "" {
		return nil, errors.New("DATABASE_URL not found in Secret Manager")
	}

	jwtSecret := secrets.GetSecret("jwt-secret", "JWT_SECRET", "")
	if jwtSecret == "" {
		return nil, errors.New("JWT_SECRET not found in Secret Manager")
	}

	// Auth service URL - can be environment variable (for container networking)
	authServiceURL := getEnvWithDefault("AUTH_SERVICE_URL", "http://localhost:8081")

	// Google Cloud settings - from environment variables
	googleProjectID := os.Getenv("GOOGLE_PROJECT_ID")
	if googleProjectID == "" {
		return nil, errors.New("GOOGLE_PROJECT_ID environment variable is not set")
	}

	// GCS bucket name - from environment variable (deployment-specific)
	googleBucketName := getEnvWithDefault("GOOGLE_BUCKET_NAME", "")
	if googleBucketName == "" {
		return nil, errors.New("GOOGLE_BUCKET_NAME environment variable is not set")
	}

	googleRegion := getEnvWithDefault("GOOGLE_REGION", "us-central1")
	transcoderLocation := getEnvWithDefault("TRANSCODER_LOCATION", "us-central1")

	// Default file upload settings
	maxFileSize := int64(500 * 1024 * 1024) // 500MB default
	allowedFormats := []string{".mp4", ".avi", ".mov", ".mkv", ".webm", ".flv"}
	uploadTimeout := 300 // 5 minutes default

	return &Config{
		Port:               port,
		DatabaseURL:        databaseURL,
		JWTSecret:          jwtSecret,
		AuthServiceURL:     authServiceURL,
		GoogleProjectID:    googleProjectID,
		GoogleBucketName:   googleBucketName,
		GoogleRegion:       googleRegion,
		TranscoderLocation: transcoderLocation,
		MaxFileSize:        maxFileSize,
		AllowedFormats:     allowedFormats,
		UploadTimeout:      uploadTimeout,
	}, nil
}

func getEnvWithDefault(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
