package services

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"cloud.google.com/go/storage"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/option"
	"upload/config"
)

type StorageService interface {
	UploadFile(ctx context.Context, filename string, content io.Reader, contentType string) (string, error)
	GetSignedURL(ctx context.Context, objectName string, expiration time.Duration) (string, error)
	DeleteFile(ctx context.Context, objectName string) error
	GenerateUniqueFileName(originalFilename, userID string) string
}

type storageService struct {
	client     *storage.Client
	bucketName string
	credsJSON  []byte // Store credentials as bytes
}

func NewStorageService(cfg *config.Config) (StorageService, error) {
	ctx := context.Background()

	var client *storage.Client
	var err error
	var credsJSON []byte

	// Check if service account key JSON is provided as environment variable
	serviceAccountJSON := os.Getenv("GOOGLE_APPLICATION_CREDENTIALS_JSON")
	if serviceAccountJSON != "" {
		// Use credentials from environment variable
		credsJSON = []byte(serviceAccountJSON)
		client, err = storage.NewClient(ctx, option.WithCredentialsJSON(credsJSON))
	} else {
		// Use application default credentials (for local development with gcloud auth)
		client, err = storage.NewClient(ctx)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to create storage client: %w", err)
	}

	return &storageService{
		client:     client,
		bucketName: cfg.GoogleBucketName,
		credsJSON:  credsJSON,
	}, nil
}

func (s *storageService) UploadFile(ctx context.Context, filename string, content io.Reader, contentType string) (string, error) {
	// Create object handle
	obj := s.client.Bucket(s.bucketName).Object(filename)

	// Create writer
	writer := obj.NewWriter(ctx)
	writer.ContentType = contentType

	// Set metadata
	writer.Metadata = map[string]string{
		"uploaded_at": time.Now().Format(time.RFC3339),
	}

	// Copy content to Google Cloud Storage
	if _, err := io.Copy(writer, content); err != nil {
		// Attempt to close the writer; ignore close error but log if needed
		_ = writer.Close()
		return "", fmt.Errorf("failed to upload file: %w", err)
	}

	// Close writer to finalize upload
	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("failed to finalize upload: %w", err)
	}

	// Return the public URL
	url := fmt.Sprintf("gs://%s/%s", s.bucketName, filename)
	return url, nil
}

func (s *storageService) GetSignedURL(ctx context.Context, objectName string, expiration time.Duration) (string, error) {
	// Sanitize: If objectName is already a signed URL, extract the path
	objectName = s.sanitizeObjectName(objectName)

	// If we have credentials from Secret Manager, use them
	if s.credsJSON != nil {
		// Parse the service account credentials
		conf, err := google.JWTConfigFromJSON(s.credsJSON)
		if err != nil {
			return "", fmt.Errorf("failed to parse credentials: %w", err)
		}

		opts := &storage.SignedURLOptions{
			Scheme:         storage.SigningSchemeV4,
			Method:         "GET",
			Expires:        time.Now().Add(expiration),
			GoogleAccessID: conf.Email,
			PrivateKey:     conf.PrivateKey,
		}

		url, err := storage.SignedURL(s.bucketName, objectName, opts)
		if err != nil {
			return "", fmt.Errorf("failed to generate signed URL: %w", err)
		}

		return url, nil
	}

	// Use default service account for signing (Cloud Run)
	// This requires the service account to have Service Account Token Creator role
	opts := &storage.SignedURLOptions{
		Scheme:  storage.SigningSchemeV4,
		Method:  "GET",
		Expires: time.Now().Add(expiration),
	}

	url, err := s.client.Bucket(s.bucketName).SignedURL(objectName, opts)
	if err != nil {
		return "", fmt.Errorf("failed to generate signed URL with default credentials: %w", err)
	}

	return url, nil
}

// sanitizeObjectName extracts the GCS object path from various input formats
// Handles: GCS paths, gs:// URLs, and already-signed URLs
func (s *storageService) sanitizeObjectName(input string) string {
	// If empty, return as-is
	if input == "" {
		return input
	}

	// Case 1: Already a clean path (e.g., "transcoded/video_id/video.mp4")
	if !strings.Contains(input, "://") && !strings.HasPrefix(input, "gs:") {
		return input
	}

	// Case 2: gs://bucket/path format
	if strings.HasPrefix(input, "gs://") {
		// Remove gs://bucket/ prefix
		parts := strings.SplitN(input, "/", 4) // ["gs:", "", "bucket", "path"]
		if len(parts) >= 4 {
			return parts[3]
		}
		return input
	}

	// Case 3: Already a signed URL (https://storage.googleapis.com/bucket/path?signature...)
	if strings.Contains(input, "storage.googleapis.com") {
		// Extract path between bucket name and query params
		// Format: https://storage.googleapis.com/BUCKET/PATH?X-Goog-...

		// Remove everything after '?' (query parameters)
		pathOnly := strings.Split(input, "?")[0]

		// Find the bucket name and extract path after it
		bucketPrefix := fmt.Sprintf("storage.googleapis.com/%s/", s.bucketName)
		if idx := strings.Index(pathOnly, bucketPrefix); idx != -1 {
			return pathOnly[idx+len(bucketPrefix):]
		}

		// Fallback: just try to extract after last bucket occurrence
		parts := strings.Split(pathOnly, "/")
		for i, part := range parts {
			if part == s.bucketName && i+1 < len(parts) {
				return strings.Join(parts[i+1:], "/")
			}
		}
	}

	// If we can't parse it, return as-is and let the signing fail with a clear error
	return input
}

func (s *storageService) DeleteFile(ctx context.Context, objectName string) error {
	obj := s.client.Bucket(s.bucketName).Object(objectName)
	if err := obj.Delete(ctx); err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}
	return nil
}

func (s *storageService) GenerateUniqueFileName(originalFilename, userID string) string {
	timestamp := time.Now().Unix()
	ext := filepath.Ext(originalFilename)
	return fmt.Sprintf("videos/%s/%d%s", userID, timestamp, ext)
}

func (s *storageService) Close() error {
	return s.client.Close()
}
