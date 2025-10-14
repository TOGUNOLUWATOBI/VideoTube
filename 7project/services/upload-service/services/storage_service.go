package services

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"cloud.google.com/go/storage"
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
}

func NewStorageService(cfg *config.Config) (StorageService, error) {
	ctx := context.Background()
	client, err := storage.NewClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create storage client: %w", err)
	}

	return &storageService{
		client:     client,
		bucketName: cfg.GoogleBucketName,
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
		writer.Close()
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
	opts := &storage.SignedURLOptions{
		Scheme:  storage.SigningSchemeV4,
		Method:  "GET",
		Expires: time.Now().Add(expiration),
	}

	url, err := s.client.Bucket(s.bucketName).SignedURL(objectName, opts)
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
