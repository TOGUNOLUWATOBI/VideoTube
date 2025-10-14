package config

import (
	"errors"
	"os"
)

// Config holds the application's configuration.
type Config struct {
	Port           string
	DatabaseURL    string
	JWTSecret      string
	AuthServiceURL string

	// Google Cloud Configuration
	GoogleProjectID       string
	GoogleBucketName      string
	GoogleCredentialsPath string
	GoogleRegion          string

	// Transcoding Configuration
	TranscoderLocation string
	WebhookSecret      string
	WebhookBaseURL     string

	// File Upload Configuration
	MaxFileSize    int64 // in bytes
	AllowedFormats []string
	UploadTimeout  int // in seconds
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return nil, errors.New("DATABASE_URL environment variable is not set")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return nil, errors.New("JWT_SECRET environment variable is not set")
	}

	authServiceURL := os.Getenv("AUTH_SERVICE_URL")
	if authServiceURL == "" {
		authServiceURL = "http://localhost:8081"
	}

	googleProjectID := os.Getenv("GOOGLE_PROJECT_ID")
	if googleProjectID == "" {
		return nil, errors.New("GOOGLE_PROJECT_ID environment variable is not set")
	}

	googleBucketName := os.Getenv("GOOGLE_BUCKET_NAME")
	if googleBucketName == "" {
		return nil, errors.New("GOOGLE_BUCKET_NAME environment variable is not set")
	}

	googleCredentialsPath := os.Getenv("GOOGLE_APPLICATION_CREDENTIALS")
	if googleCredentialsPath == "" {
		return nil, errors.New("GOOGLE_APPLICATION_CREDENTIALS environment variable is not set")
	}

	googleRegion := os.Getenv("GOOGLE_REGION")
	if googleRegion == "" {
		googleRegion = "us-central1"
	}

	transcoderLocation := os.Getenv("TRANSCODER_LOCATION")
	if transcoderLocation == "" {
		transcoderLocation = "us-central1"
	}

	webhookSecret := os.Getenv("WEBHOOK_SECRET")
	if webhookSecret == "" {
		return nil, errors.New("WEBHOOK_SECRET environment variable is not set")
	}

	webhookBaseURL := os.Getenv("WEBHOOK_BASE_URL")
	if webhookBaseURL == "" {
		webhookBaseURL = "http://localhost:8082"
	}

	// Default file upload settings
	maxFileSize := int64(500 * 1024 * 1024) // 500MB default
	allowedFormats := []string{".mp4", ".avi", ".mov", ".mkv", ".webm", ".flv"}
	uploadTimeout := 300 // 5 minutes default

	return &Config{
		Port:                  port,
		DatabaseURL:           databaseURL,
		JWTSecret:             jwtSecret,
		AuthServiceURL:        authServiceURL,
		GoogleProjectID:       googleProjectID,
		GoogleBucketName:      googleBucketName,
		GoogleCredentialsPath: googleCredentialsPath,
		GoogleRegion:          googleRegion,
		TranscoderLocation:    transcoderLocation,
		WebhookSecret:         webhookSecret,
		WebhookBaseURL:        webhookBaseURL,
		MaxFileSize:           maxFileSize,
		AllowedFormats:        allowedFormats,
		UploadTimeout:         uploadTimeout,
	}, nil
}
