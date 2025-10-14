package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"upload/models"
	"upload/repositories"
)

type WebhookService interface {
	HandleTranscodingWebhook(ctx context.Context, payload []byte) error
	UpdateTranscodeJobStatus(ctx context.Context, googleJobID string, status models.TranscodeJobStatus, progress int, errorMsg string) error
	ProcessJobCompletion(ctx context.Context, transcodeJob *models.TranscodeJob) error
}

type webhookService struct {
	transcodeRepo  repositories.TranscodeJobRepository
	videoRepo      repositories.VideoRepository
	storageService StorageService
}

func NewWebhookService(
	transcodeRepo repositories.TranscodeJobRepository,
	videoRepo repositories.VideoRepository,
	storageService StorageService,
) WebhookService {
	return &webhookService{
		transcodeRepo:  transcodeRepo,
		videoRepo:      videoRepo,
		storageService: storageService,
	}
}

// GoogleTranscoderWebhookPayload represents the webhook payload from Google Transcoder
type GoogleTranscoderWebhookPayload struct {
	JobID      string `json:"jobId"`
	JobName    string `json:"jobName"`
	State      string `json:"state"`
	Progress   int    `json:"progress"`
	ErrorMsg   string `json:"errorMessage,omitempty"`
	OutputURI  string `json:"outputUri,omitempty"`
	CreateTime string `json:"createTime"`
	StartTime  string `json:"startTime,omitempty"`
	EndTime    string `json:"endTime,omitempty"`
}

func (s *webhookService) HandleTranscodingWebhook(ctx context.Context, payload []byte) error {
	var webhookPayload GoogleTranscoderWebhookPayload
	if err := json.Unmarshal(payload, &webhookPayload); err != nil {
		return fmt.Errorf("failed to parse webhook payload: %w", err)
	}

	// Convert Google state to our status
	status := s.convertGoogleStateToStatus(webhookPayload.State)

	// Update the transcoding job
	if err := s.UpdateTranscodeJobStatus(ctx, webhookPayload.JobName, status, webhookPayload.Progress, webhookPayload.ErrorMsg); err != nil {
		return fmt.Errorf("failed to update transcode job status: %w", err)
	}

	// If job is completed, process the completion
	if status == models.TranscodeJobStatusSucceeded || status == models.TranscodeJobStatusFailed {
		transcodeJob, err := s.transcodeRepo.GetByGoogleJobID(webhookPayload.JobName)
		if err != nil {
			return fmt.Errorf("failed to get transcode job: %w", err)
		}

		if err := s.ProcessJobCompletion(ctx, transcodeJob); err != nil {
			return fmt.Errorf("failed to process job completion: %w", err)
		}
	}

	return nil
}

func (s *webhookService) UpdateTranscodeJobStatus(ctx context.Context, googleJobID string, status models.TranscodeJobStatus, progress int, errorMsg string) error {
	// Get the transcoding job
	transcodeJob, err := s.transcodeRepo.GetByGoogleJobID(googleJobID)
	if err != nil {
		return fmt.Errorf("transcode job not found: %w", err)
	}

	// Update status and progress
	transcodeJob.Status = status
	transcodeJob.Progress = progress
	transcodeJob.ErrorMsg = errorMsg
	transcodeJob.UpdatedAt = time.Now()

	// Set timestamps based on status
	now := time.Now()
	switch status {
	case models.TranscodeJobStatusRunning:
		if transcodeJob.StartedAt == nil {
			transcodeJob.StartedAt = &now
		}
	case models.TranscodeJobStatusSucceeded, models.TranscodeJobStatusFailed, models.TranscodeJobStatusCancelled:
		if transcodeJob.FinishedAt == nil {
			transcodeJob.FinishedAt = &now
		}
	}

	// Save to database
	return s.transcodeRepo.Update(transcodeJob)
}

func (s *webhookService) ProcessJobCompletion(ctx context.Context, transcodeJob *models.TranscodeJob) error {
	// Get the associated video
	video, err := s.videoRepo.GetByID(transcodeJob.VideoID)
	if err != nil {
		return fmt.Errorf("video not found: %w", err)
	}

	if transcodeJob.Status == models.TranscodeJobStatusSucceeded {
		// Generate URLs for different qualities
		urls, err := s.generateTranscodedURLs(ctx, transcodeJob)
		if err != nil {
			return fmt.Errorf("failed to generate transcoded URLs: %w", err)
		}

		// Update transcode job with URLs
		transcodeJob.URLs = *urls
		if err := s.transcodeRepo.Update(transcodeJob); err != nil {
			return fmt.Errorf("failed to update transcode job URLs: %w", err)
		}

		// Update video status to ready
		video.Status = models.VideoStatusReady
	} else {
		// Update video status to failed
		video.Status = models.VideoStatusFailed
	}

	video.UpdatedAt = time.Now()
	return s.videoRepo.Update(video)
}

func (s *webhookService) convertGoogleStateToStatus(googleState string) models.TranscodeJobStatus {
	switch strings.ToUpper(googleState) {
	case "PENDING":
		return models.TranscodeJobStatusPending
	case "RUNNING":
		return models.TranscodeJobStatusRunning
	case "SUCCEEDED":
		return models.TranscodeJobStatusSucceeded
	case "FAILED":
		return models.TranscodeJobStatusFailed
	case "CANCELLED":
		return models.TranscodeJobStatusCancelled
	default:
		return models.TranscodeJobStatusPending
	}
}

func (s *webhookService) generateTranscodedURLs(ctx context.Context, transcodeJob *models.TranscodeJob) (*models.TranscodedURLs, error) {
	baseOutputPath := fmt.Sprintf("transcoded/%s", transcodeJob.VideoID)

	// Generate signed URLs for different qualities
	// These paths would match the output configuration in the transcoder service
	urls := &models.TranscodedURLs{}

	// Generate URLs for each quality (24 hour expiration for now)
	expiration := 24 * time.Hour

	if url, err := s.storageService.GetSignedURL(ctx, fmt.Sprintf("%s/mux-1080p.mp4", baseOutputPath), expiration); err == nil {
		urls.HD1080 = url
	}

	if url, err := s.storageService.GetSignedURL(ctx, fmt.Sprintf("%s/mux-720p.mp4", baseOutputPath), expiration); err == nil {
		urls.HD720 = url
	}

	if url, err := s.storageService.GetSignedURL(ctx, fmt.Sprintf("%s/mux-480p.mp4", baseOutputPath), expiration); err == nil {
		urls.SD480 = url
	}

	if url, err := s.storageService.GetSignedURL(ctx, fmt.Sprintf("%s/mux-360p.mp4", baseOutputPath), expiration); err == nil {
		urls.SD360 = url
	}

	// Generate thumbnail URL if available
	if url, err := s.storageService.GetSignedURL(ctx, fmt.Sprintf("%s/thumbnail.jpg", baseOutputPath), expiration); err == nil {
		urls.Thumbnail = url
	}

	return urls, nil
}
