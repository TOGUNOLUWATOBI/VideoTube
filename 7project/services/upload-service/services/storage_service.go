package services

import (
	"context"
	"fmt"
	"io"
	"io/ioutil"
	"path/filepath"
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
	credsPath  string
}

func NewStorageService(cfg *config.Config) (StorageService, error) {
	ctx := context.Background()
	// Explicitly pass credentials file to ensure the client uses the intended service account
	client, err := storage.NewClient(ctx, option.WithCredentialsFile(cfg.GoogleCredentialsPath))
	if err != nil {
		return nil, fmt.Errorf("failed to create storage client: %w", err)
	}

	return &storageService{
		client:     client,
		bucketName: cfg.GoogleBucketName,
		credsPath:  cfg.GoogleCredentialsPath,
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
	// Read service account credentials
	jsonKey, err := ioutil.ReadFile(s.credsPath)
	if err != nil {
		return "", fmt.Errorf("failed to read credentials file: %w", err)
	}

	// Parse the service account credentials
	conf, err := google.JWTConfigFromJSON(jsonKey)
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
