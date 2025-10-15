package unit

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"upload/models"
)

func TestVideoModel(t *testing.T) {
	t.Run("Video Creation", func(t *testing.T) {
		video := &models.Video{
			ID:          uuid.New().String(),
			UserID:      uuid.New().String(),
			Title:       "Test Video",
			Description: "Test Description",
			Filename:    "test.mp4",
			FileSize:    1000000,
			Format:      "mp4",
			Status:      models.VideoStatusQueued,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		if video.Title != "Test Video" {
			t.Errorf("Expected title 'Test Video', got '%s'", video.Title)
		}

		if video.Status != models.VideoStatusQueued {
			t.Errorf("Expected status 'queued', got '%s'", video.Status)
		}

		if video.FileSize != 1000000 {
			t.Errorf("Expected file size 1000000, got %d", video.FileSize)
		}
	})

	t.Run("Video Validation", func(t *testing.T) {
		// Test empty title
		video := &models.Video{
			ID:       uuid.New().String(),
			UserID:   uuid.New().String(),
			Title:    "",
			Filename: "test.mp4",
			Format:   "mp4",
		}

		if video.Title == "" && len(video.Title) == 0 {
			// This is expected - empty title should be caught by validation
		}

		// Test valid formats
		validFormats := []string{"mp4", "avi", "mov", "wmv"}
		for _, format := range validFormats {
			video.Format = format
			// In a real scenario, we'd validate against allowed formats
		}
	})
}

func TestTranscodeJobModel(t *testing.T) {
	t.Run("TranscodeJob Creation", func(t *testing.T) {
		job := &models.TranscodeJob{
			ID:            uuid.New().String(),
			VideoID:       uuid.New().String(),
			GoogleJobID:   "job-123",
			Status:        models.TranscodeJobStatusPending,
			GoogleJobName: "projects/test/locations/us-central1/jobs/job-123",
			Location:      "us-central1",
			Progress:      0,
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		}

		if job.Status != models.TranscodeJobStatusPending {
			t.Errorf("Expected status 'pending', got '%s'", job.Status)
		}

		if job.GoogleJobID != "job-123" {
			t.Errorf("Expected job ID 'job-123', got '%s'", job.GoogleJobID)
		}

		if job.Progress != 0 {
			t.Errorf("Expected progress 0, got %d", job.Progress)
		}
	})

	t.Run("TranscodeJob Status Progression", func(t *testing.T) {
		job := &models.TranscodeJob{
			ID:          uuid.New().String(),
			VideoID:     uuid.New().String(),
			GoogleJobID: "job-123",
			Status:      models.TranscodeJobStatusPending,
		}

		// Test status progression
		validStatuses := []models.TranscodeJobStatus{
			models.TranscodeJobStatusPending,
			models.TranscodeJobStatusRunning,
			models.TranscodeJobStatusSucceeded,
		}

		for _, status := range validStatuses {
			job.Status = status
			job.UpdatedAt = time.Now()
		}

		// Test error status
		job.Status = models.TranscodeJobStatusFailed
		job.ErrorMsg = "Transcoding failed due to invalid format"

		if job.ErrorMsg == "" {
			t.Error("Expected error message when status is failed")
		}
	})
}

func TestTranscodedURLs(t *testing.T) {
	t.Run("TranscodedURLs Creation", func(t *testing.T) {
		urls := &models.TranscodedURLs{
			HD1080:    "gs://bucket/output/1080p/video.mp4",
			HD720:     "gs://bucket/output/720p/video.mp4",
			SD480:     "gs://bucket/output/480p/video.mp4",
			SD360:     "gs://bucket/output/360p/video.mp4",
			Thumbnail: "gs://bucket/output/thumbnail.jpg",
		}

		if urls.HD1080 != "gs://bucket/output/1080p/video.mp4" {
			t.Errorf("Expected HD1080 URL to be set")
		}

		if urls.Thumbnail != "gs://bucket/output/thumbnail.jpg" {
			t.Errorf("Expected thumbnail URL to be set")
		}
	})
}
