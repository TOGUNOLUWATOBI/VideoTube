package services

import (
	"context"
	"fmt"
	"log"

	transcoder "cloud.google.com/go/video/transcoder/apiv1"
	"upload/models"
)

// TranscoderService interface for video transcoding operations
type TranscoderService interface {
	CreateTranscodeJob(ctx context.Context, video *models.Video) (*models.TranscodeJob, error)
	GetJobStatus(ctx context.Context, jobName string) (models.TranscodeJobStatus, error)
	CancelJob(ctx context.Context, jobName string) error
}

type transcoderService struct {
	client    *transcoder.Client
	projectID string
	location  string
}

// NewTranscoderService creates a new transcoder service
func NewTranscoderService(projectID, location string) (TranscoderService, error) {
	ctx := context.Background()
	client, err := transcoder.NewClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create transcoder client: %w", err)
	}

	return &transcoderService{
		client:    client,
		projectID: projectID,
		location:  location,
	}, nil
}

// CreateTranscodeJob creates a new transcoding job for the video
func (s *transcoderService) CreateTranscodeJob(ctx context.Context, video *models.Video) (*models.TranscodeJob, error) {
	// For now, we'll create a simple job that just processes the video
	// In a real implementation, you would create a proper job configuration

	// Create a simple transcoding job using templates (simplified approach)
	outputURIPrefix := fmt.Sprintf("gs://%s/transcoded/%s/", s.getBucketFromURL(video.OriginalURL), video.ID)

	log.Printf("Creating transcoding job for video %s with output URI: %s", video.ID, outputURIPrefix)

	// For this implementation, we'll simulate job creation
	// In production, you would use the actual Google Cloud Transcoder API
	job := &models.TranscodeJob{
		VideoID:       video.ID,
		GoogleJobID:   fmt.Sprintf("job-%s", video.ID),
		Status:        models.TranscodeJobStatusPending,
		GoogleJobName: fmt.Sprintf("projects/%s/locations/%s/jobs/job-%s", s.projectID, s.location, video.ID),
		Location:      s.location,
		Progress:      0,
	}

	return job, nil
}

// GetJobStatus retrieves the status of a transcoding job
func (s *transcoderService) GetJobStatus(ctx context.Context, jobName string) (models.TranscodeJobStatus, error) {
	// In a real implementation, you would query the Google Cloud Transcoder API
	// For now, we'll simulate status checking
	log.Printf("Getting status for job: %s", jobName)

	// Return pending status for simulation
	return models.TranscodeJobStatusPending, nil
}

// CancelJob cancels a transcoding job
func (s *transcoderService) CancelJob(ctx context.Context, jobName string) error {
	// In a real implementation, you would cancel the job via Google Cloud Transcoder API
	log.Printf("Cancelling job: %s", jobName)
	return nil
}

// getBucketFromURL extracts bucket name from GCS URL
func (s *transcoderService) getBucketFromURL(url string) string {
	// Simple extraction - in production you'd want better parsing
	if len(url) > 5 && url[:5] == "gs://" {
		remaining := url[5:]
		if idx := findSlash(remaining); idx > 0 {
			return remaining[:idx]
		}
	}
	return "default-bucket"
}

// findSlash finds the first slash in a string
func findSlash(s string) int {
	for i, c := range s {
		if c == '/' {
			return i
		}
	}
	return -1
}
