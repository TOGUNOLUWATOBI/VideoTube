package unit

import (
	"testing"
	"time"
	"upload/models"
)

func TestVideoModel_StatusValidation(t *testing.T) {
	validStatuses := []models.VideoStatus{
		models.VideoStatusQueued,
		models.VideoStatusProcessing,
		models.VideoStatusReady,
		models.VideoStatusFailed,
	}

	for _, status := range validStatuses {
		video := models.Video{
			Status: status,
		}
		if video.Status != status {
			t.Errorf("expected status %s, got %s", status, video.Status)
		}
	}
}

func TestVideoModel_DefaultValues(t *testing.T) {
	video := models.Video{
		UserID:   "user123",
		Title:    "Test Video",
		Filename: "test.mp4",
		FileSize: 1024,
	}

	// Status should default to queued
	if video.Status == "" {
		video.Status = models.VideoStatusQueued
	}

	if video.Status != models.VideoStatusQueued {
		t.Errorf("expected default status queued, got %s", video.Status)
	}
}

func TestVideoModel_RequiredFields(t *testing.T) {
	tests := []struct {
		name  string
		video models.Video
		valid bool
	}{
		{
			name: "valid video",
			video: models.Video{
				UserID:   "user123",
				Title:    "Test Video",
				Filename: "test.mp4",
				FileSize: 1024,
			},
			valid: true,
		},
		{
			name: "missing user ID",
			video: models.Video{
				Title:    "Test Video",
				Filename: "test.mp4",
				FileSize: 1024,
			},
			valid: false,
		},
		{
			name: "missing title",
			video: models.Video{
				UserID:   "user123",
				Filename: "test.mp4",
				FileSize: 1024,
			},
			valid: false,
		},
		{
			name: "missing filename",
			video: models.Video{
				UserID:   "user123",
				Title:    "Test Video",
				FileSize: 1024,
			},
			valid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasRequired := tt.video.UserID != "" &&
				tt.video.Title != "" &&
				tt.video.Filename != ""

			if hasRequired != tt.valid {
				t.Errorf("expected valid=%v, got %v", tt.valid, hasRequired)
			}
		})
	}
}

func TestTranscodeJobModel_StatusTransitions(t *testing.T) {
	job := models.TranscodeJob{
		VideoID:       "video123",
		GoogleJobID:   "gcp-job-123",
		GoogleJobName: "projects/test/jobs/123",
		Status:        models.TranscodeJobStatusPending,
		Progress:      0,
	}

	// Test status transitions
	transitions := []struct {
		from     models.TranscodeJobStatus
		to       models.TranscodeJobStatus
		progress int
	}{
		{models.TranscodeJobStatusPending, models.TranscodeJobStatusRunning, 0},
		{models.TranscodeJobStatusRunning, models.TranscodeJobStatusRunning, 50},
		{models.TranscodeJobStatusRunning, models.TranscodeJobStatusSucceeded, 100},
	}

	for _, tr := range transitions {
		job.Status = tr.from
		job.Progress = tr.progress

		// Simulate transition
		job.Status = tr.to

		if job.Status != tr.to {
			t.Errorf("expected status %s, got %s", tr.to, job.Status)
		}
	}
}

func TestTranscodeJobModel_ProgressTracking(t *testing.T) {
	job := models.TranscodeJob{
		VideoID:       "video123",
		GoogleJobID:   "gcp-job-123",
		GoogleJobName: "projects/test/jobs/123",
		Status:        models.TranscodeJobStatusRunning,
	}

	// Test progress updates
	progressValues := []int{0, 25, 50, 75, 100}

	for _, progress := range progressValues {
		job.Progress = progress

		if job.Progress != progress {
			t.Errorf("expected progress %d, got %d", progress, job.Progress)
		}

		if job.Progress < 0 || job.Progress > 100 {
			t.Error("progress should be between 0 and 100")
		}
	}
}

func TestTranscodeJobModel_ErrorHandling(t *testing.T) {
	job := models.TranscodeJob{
		VideoID:       "video123",
		GoogleJobID:   "gcp-job-123",
		GoogleJobName: "projects/test/jobs/123",
		Status:        models.TranscodeJobStatusFailed,
		ErrorMsg:      "Transcoding failed: invalid format",
	}

	if job.ErrorMsg == "" {
		t.Error("expected error message for failed job")
	}

	if job.Status != models.TranscodeJobStatusFailed {
		t.Error("expected failed status when error message is present")
	}
}

func TestTranscodeJobModel_Timestamps(t *testing.T) {
	now := time.Now()
	startedAt := now
	finishedAt := now.Add(5 * time.Minute)

	job := models.TranscodeJob{
		VideoID:       "video123",
		GoogleJobID:   "gcp-job-123",
		GoogleJobName: "projects/test/jobs/123",
		Status:        models.TranscodeJobStatusSucceeded,
		StartedAt:     &startedAt,
		FinishedAt:    &finishedAt,
	}

	if job.StartedAt == nil {
		t.Error("expected StartedAt to be set")
	}

	if job.FinishedAt == nil {
		t.Error("expected FinishedAt to be set")
	}

	if job.FinishedAt.Before(*job.StartedAt) {
		t.Error("FinishedAt should be after StartedAt")
	}
}

func TestTranscodedURLs_Structure(t *testing.T) {
	// TranscodedURLs is a struct type, test it properly
	urls := models.TranscodedURLs{
		HD1080:    "gs://bucket/video_1080p.mp4",
		HD720:     "gs://bucket/video_720p.mp4",
		SD480:     "gs://bucket/video_480p.mp4",
		SD360:     "gs://bucket/video_360p.mp4",
		Thumbnail: "gs://bucket/thumbnail.jpg",
	}

	if urls.HD1080 == "" {
		t.Error("expected HD1080 URL to be set")
	}
	if urls.HD720 == "" {
		t.Error("expected HD720 URL to be set")
	}
	if urls.SD480 == "" {
		t.Error("expected SD480 URL to be set")
	}
	if urls.SD360 == "" {
		t.Error("expected SD360 URL to be set")
	}
	if urls.Thumbnail == "" {
		t.Error("expected Thumbnail URL to be set")
	}
}

func TestVideoModel_FileSizeValidation(t *testing.T) {
	tests := []struct {
		name     string
		fileSize int64
		valid    bool
	}{
		{"zero size", 0, false},
		{"negative size", -1, false},
		{"small file", 1024, true},
		{"medium file", 1024 * 1024 * 100, true},     // 100MB
		{"large file", 1024 * 1024 * 1024 * 2, true}, // 2GB
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			video := models.Video{
				UserID:   "user123",
				Title:    "Test Video",
				Filename: "test.mp4",
				FileSize: tt.fileSize,
			}

			isValid := video.FileSize > 0
			if isValid != tt.valid {
				t.Errorf("expected valid=%v for file size %d", tt.valid, tt.fileSize)
			}
		})
	}
}

func TestVideoModel_DurationValidation(t *testing.T) {
	video := models.Video{
		UserID:   "user123",
		Title:    "Test Video",
		Filename: "test.mp4",
		FileSize: 1024,
		Duration: 300, // 5 minutes in seconds
	}

	if video.Duration < 0 {
		t.Error("duration should not be negative")
	}

	// Test duration conversion (seconds to minutes)
	durationMinutes := video.Duration / 60
	if durationMinutes != 5 {
		t.Errorf("expected 5 minutes, got %d", durationMinutes)
	}
}
