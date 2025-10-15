package services

import (
	"context"
	"fmt"
	"log"
	"time"

	"upload/models"
	"upload/repositories"
)

// JobPollerService polls Google Transcoder jobs and updates database when complete
type JobPollerService interface {
	Start(ctx context.Context)
	PollJob(ctx context.Context, jobName string) error
}

type jobPollerService struct {
	transcodeRepo     repositories.TranscodeJobRepository
	videoRepo         repositories.VideoRepository
	transcoderService TranscoderService
	storageService    StorageService
	pollInterval      time.Duration
}

func NewJobPollerService(
	transcodeRepo repositories.TranscodeJobRepository,
	videoRepo repositories.VideoRepository,
	transcoderService TranscoderService,
	storageService StorageService,
	pollInterval time.Duration,
) JobPollerService {
	return &jobPollerService{
		transcodeRepo:     transcodeRepo,
		videoRepo:         videoRepo,
		transcoderService: transcoderService,
		storageService:    storageService,
		pollInterval:      pollInterval,
	}
}

// Start begins polling all pending/running jobs
func (s *jobPollerService) Start(ctx context.Context) {
	log.Println("Starting job poller service...")
	ticker := time.NewTicker(s.pollInterval)
	defer ticker.Stop()

	// Poll immediately on start
	s.pollAllPendingJobs(ctx)

	for {
		select {
		case <-ticker.C:
			s.pollAllPendingJobs(ctx)
		case <-ctx.Done():
			log.Println("Job poller service stopped")
			return
		}
	}
}

func (s *jobPollerService) pollAllPendingJobs(ctx context.Context) {
	// Get all jobs that are still processing
	jobs, err := s.transcodeRepo.GetPendingJobs()
	if err != nil {
		log.Printf("Error fetching pending jobs: %v", err)
		return
	}

	if len(jobs) == 0 {
		return
	}

	log.Printf("Polling %d pending/running jobs...", len(jobs))

	for _, job := range jobs {
		if err := s.PollJob(ctx, job.GoogleJobName); err != nil {
			log.Printf("Error polling job %s: %v", job.GoogleJobName, err)
		}
	}
}

// PollJob checks status of a specific job and updates database if completed
func (s *jobPollerService) PollJob(ctx context.Context, jobName string) error {
	// Get current status from Google
	status, err := s.transcoderService.GetJobStatus(ctx, jobName)
	if err != nil {
		return fmt.Errorf("failed to get job status: %w", err)
	}

	// Get the job from database
	job, err := s.transcodeRepo.GetByGoogleJobName(jobName)
	if err != nil {
		return fmt.Errorf("failed to get job from database: %w", err)
	}

	// If status hasn't changed, skip
	if job.Status == status {
		return nil
	}

	log.Printf("Job %s status changed: %s -> %s", jobName, job.Status, status)

	// Update job status in database
	job.Status = status
	job.UpdatedAt = time.Now()

	now := time.Now()
	switch status {
	case models.TranscodeJobStatusRunning:
		if job.StartedAt == nil {
			job.StartedAt = &now
		}
		job.Progress = 50
	case models.TranscodeJobStatusSucceeded:
		if job.FinishedAt == nil {
			job.FinishedAt = &now
		}
		job.Progress = 100
	case models.TranscodeJobStatusFailed:
		if job.FinishedAt == nil {
			job.FinishedAt = &now
		}
		job.Progress = 0
	}

	if err := s.transcodeRepo.Update(job); err != nil {
		return fmt.Errorf("failed to update job: %w", err)
	}

	// If job completed, update video and generate URLs
	if status == models.TranscodeJobStatusSucceeded || status == models.TranscodeJobStatusFailed {
		if err := s.processJobCompletion(ctx, job); err != nil {
			return fmt.Errorf("failed to process job completion: %w", err)
		}
	}

	return nil
}

func (s *jobPollerService) processJobCompletion(ctx context.Context, job *models.TranscodeJob) error {
	// Get the associated video
	video, err := s.videoRepo.GetByID(job.VideoID)
	if err != nil {
		return fmt.Errorf("video not found: %w", err)
	}

	if job.Status == models.TranscodeJobStatusSucceeded {
		log.Printf("Job %s succeeded, generating URLs for video %s", job.GoogleJobName, video.ID)

		// Generate signed URLs for the transcoded files
		urls, err := s.generateTranscodedURLs(ctx, job)
		if err != nil {
			log.Printf("Warning: failed to generate signed URLs: %v", err)
			// Still update job with GCS paths even if signed URLs fail
		} else {
			job.URLs = *urls
			if err := s.transcodeRepo.Update(job); err != nil {
				return fmt.Errorf("failed to update job URLs: %w", err)
			}
		}

		// Update video status to ready
		video.Status = models.VideoStatusReady
		log.Printf("Video %s is now ready with transcoded files", video.ID)
	} else {
		// Job failed
		video.Status = models.VideoStatusFailed
		log.Printf("Video %s transcoding failed", video.ID)
	}

	video.UpdatedAt = time.Now()
	return s.videoRepo.Update(video)
}

func (s *jobPollerService) generateTranscodedURLs(ctx context.Context, job *models.TranscodeJob) (*models.TranscodedURLs, error) {
	// The files are in: gs://bucket/transcoded/VIDEO_ID/video_1080p.mp4 etc.
	basePath := fmt.Sprintf("transcoded/%s", job.VideoID)

	urls := &models.TranscodedURLs{}

	// Generate signed URLs (24 hour expiration)
	expiration := 24 * time.Hour

	// Try to generate signed URL for each quality
	// If it fails, just use the GCS path
	if url, err := s.storageService.GetSignedURL(ctx, fmt.Sprintf("%s/video_1080p.mp4", basePath), expiration); err == nil {
		urls.HD1080 = url
	} else {
		urls.HD1080 = fmt.Sprintf("gs://bucket/%s/video_1080p.mp4", basePath)
		log.Printf("Using GCS path for 1080p: %v", err)
	}

	if url, err := s.storageService.GetSignedURL(ctx, fmt.Sprintf("%s/video_720p.mp4", basePath), expiration); err == nil {
		urls.HD720 = url
	} else {
		urls.HD720 = fmt.Sprintf("gs://bucket/%s/video_720p.mp4", basePath)
	}

	if url, err := s.storageService.GetSignedURL(ctx, fmt.Sprintf("%s/video_480p.mp4", basePath), expiration); err == nil {
		urls.SD480 = url
	} else {
		urls.SD480 = fmt.Sprintf("gs://bucket/%s/video_480p.mp4", basePath)
	}

	if url, err := s.storageService.GetSignedURL(ctx, fmt.Sprintf("%s/video_360p.mp4", basePath), expiration); err == nil {
		urls.SD360 = url
	} else {
		urls.SD360 = fmt.Sprintf("gs://bucket/%s/video_360p.mp4", basePath)
	}

	return urls, nil
}
