package integration

import (
	"os"
	"testing"
	"time"

	"upload/models"
	"upload/repositories"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// SQLite-compatible test models
type TestVideo struct {
	ID           string             `gorm:"primaryKey" json:"id"`
	UserID       string             `gorm:"not null;index" json:"user_id"`
	Title        string             `gorm:"not null" json:"title"`
	Description  string             `json:"description"`
	Filename     string             `gorm:"not null" json:"filename"`
	OriginalURL  string             `json:"original_url"`
	Status       models.VideoStatus `gorm:"default:'queued'" json:"status"`
	IsPublic     bool               `gorm:"not null" json:"is_public"`
	ThumbnailURL string             `json:"thumbnail_url,omitempty"`
	FileSize     int64              `gorm:"not null" json:"file_size"`
	Duration     int64              `json:"duration"`
	Format       string             `json:"format"`
	Resolution   string             `json:"resolution"`
	CreatedAt    time.Time          `json:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at"`
}

func (TestVideo) TableName() string {
	return "videos"
}

type TestTranscodeJob struct {
	ID            string                    `gorm:"primaryKey" json:"id"`
	VideoID       string                    `gorm:"not null;index" json:"video_id"`
	GoogleJobID   string                    `gorm:"unique;not null" json:"google_job_id"`
	GoogleJobName string                    `gorm:"not null" json:"google_job_name"`
	Status        models.TranscodeJobStatus `gorm:"default:'pending'" json:"status"`
	Progress      int                       `gorm:"default:0" json:"progress"`
	ErrorMsg      string                    `json:"error_msg,omitempty"`
	URLs          models.TranscodedURLs     `gorm:"type:text" json:"urls,omitempty"` // Uses the custom serialization
	Location      string                    `json:"location"`
	CreatedAt     time.Time                 `json:"created_at"`
	UpdatedAt     time.Time                 `json:"updated_at"`
	StartedAt     *time.Time                `json:"started_at,omitempty"`
	FinishedAt    *time.Time                `json:"finished_at,omitempty"`
}

func (TestTranscodeJob) TableName() string {
	return "transcode_jobs"
}

var testDB *gorm.DB

func TestMain(m *testing.M) {
	// Setup test database
	setupTestDB()

	// Run tests
	code := m.Run()

	// Cleanup
	cleanupTestDB()

	os.Exit(code)
}

func setupTestDB() {
	// Use SQLite in-memory database for testing
	var err error
	testDB, err = gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		panic("Failed to connect to test database: " + err.Error())
	}

	// Auto-migrate test tables using SQLite-compatible models
	testDB.AutoMigrate(&TestVideo{}, &TestTranscodeJob{})
}

func cleanupTestDB() {
	if testDB != nil {
		// Clean up test data
		testDB.Exec("DELETE FROM transcode_jobs")
		testDB.Exec("DELETE FROM videos")

		// Close the database connection
		sqlDB, _ := testDB.DB()
		if sqlDB != nil {
			sqlDB.Close()
		}
	}
}

func TestVideoRepository_Integration(t *testing.T) {
	repo := repositories.NewVideoRepository(testDB)

	t.Run("Create and Retrieve Video", func(t *testing.T) {
		video := &models.Video{
			Title:       "Integration Test Video",
			Description: "Test video for integration testing",
			Filename:    "test.mp4",
			FileSize:    1000000,
			Format:      "mp4",
			Status:      models.VideoStatusQueued,
			OriginalURL: "gs://test-bucket/test.mp4",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		// Create video
		err := repo.Create(video)
		if err != nil {
			t.Fatalf("Failed to create video: %v", err)
		}

		// Retrieve video
		retrieved, err := repo.GetByID(video.ID)
		if err != nil {
			t.Fatalf("Failed to retrieve video: %v", err)
		}

		if retrieved.Title != video.Title {
			t.Errorf("Expected title '%s', got '%s'", video.Title, retrieved.Title)
		}

		if retrieved.UserID != video.UserID {
			t.Errorf("Expected user ID '%s', got '%s'", video.UserID, retrieved.UserID)
		}
	})

	t.Run("Update Video Status", func(t *testing.T) {
		video := &models.Video{
			Title:    "Update Test Video",
			Filename: "update_test.mp4",
			Format:   "mp4",
			Status:   models.VideoStatusQueued,
		}

		// Create video
		err := repo.Create(video)
		if err != nil {
			t.Fatalf("Failed to create video: %v", err)
		}

		// Update status
		video.Status = models.VideoStatusProcessing
		video.UpdatedAt = time.Now()

		err = repo.Update(video)
		if err != nil {
			t.Fatalf("Failed to update video: %v", err)
		}

		// Verify update
		updated, err := repo.GetByID(video.ID)
		if err != nil {
			t.Fatalf("Failed to retrieve updated video: %v", err)
		}

		if updated.Status != models.VideoStatusProcessing {
			t.Errorf("Expected status '%s', got '%s'", models.VideoStatusProcessing, updated.Status)
		}
	})

	t.Run("Get Videos by User ID", func(t *testing.T) {
		userID := "test-user-123"

		// Create multiple videos for the same user
		videos := []*models.Video{
			{
				UserID:   userID,
				Title:    "User Video 1",
				Filename: "user1.mp4",
				Format:   "mp4",
				Status:   models.VideoStatusQueued,
			},
			{
				UserID:   userID,
				Title:    "User Video 2",
				Filename: "user2.mp4",
				Format:   "mp4",
				Status:   models.VideoStatusReady,
			},
		}

		for _, video := range videos {
			err := repo.Create(video)
			if err != nil {
				t.Fatalf("Failed to create video: %v", err)
			}
		}

		// Retrieve videos by user ID
		userVideos, err := repo.GetByUserID(userID)
		if err != nil {
			t.Fatalf("Failed to retrieve videos by user ID: %v", err)
		}

		if len(userVideos) < 2 {
			t.Errorf("Expected at least 2 videos, got %d", len(userVideos))
		}

		for _, video := range userVideos {
			if video.UserID != userID {
				t.Errorf("Expected user ID '%s', got '%s'", userID, video.UserID)
			}
		}
	})
}

func TestTranscodeRepository_Integration(t *testing.T) {
	repo := repositories.NewTranscodeJobRepository(testDB)
	videoRepo := repositories.NewVideoRepository(testDB)

	t.Run("Create and Retrieve Transcode Job", func(t *testing.T) {
		// First create a video
		video := &models.Video{
			Title:    "Video for Transcoding",
			Filename: "transcode.mp4",
			Format:   "mp4",
			Status:   models.VideoStatusQueued,
		}

		err := videoRepo.Create(video)
		if err != nil {
			t.Fatalf("Failed to create video: %v", err)
		}

		// Create transcode job with URLs
		urls := models.TranscodedURLs{
			HD1080: "gs://bucket/video_1080p.mp4",
			HD720:  "gs://bucket/video_720p.mp4",
		}

		job := &models.TranscodeJob{
			VideoID:       video.ID,
			GoogleJobID:   "job-integration-test",
			Status:        models.TranscodeJobStatusPending,
			GoogleJobName: "projects/test/locations/us-central1/jobs/job-integration-test",
			Location:      "us-central1",
			Progress:      0,
			URLs:          urls,
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		}

		err = repo.Create(job)
		if err != nil {
			t.Fatalf("Failed to create transcode job: %v", err)
		}

		// Retrieve job by video ID
		retrieved, err := repo.GetByVideoID(video.ID)
		if err != nil {
			t.Fatalf("Failed to retrieve transcode job: %v", err)
		}

		if retrieved.GoogleJobID != job.GoogleJobID {
			t.Errorf("Expected job ID '%s', got '%s'", job.GoogleJobID, retrieved.GoogleJobID)
		}

		if retrieved.Status != models.TranscodeJobStatusPending {
			t.Errorf("Expected status '%s', got '%s'", models.TranscodeJobStatusPending, retrieved.Status)
		}

		// Verify URLs were serialized and deserialized correctly
		if retrieved.URLs.HD1080 != urls.HD1080 {
			t.Errorf("Expected HD1080 URL '%s', got '%s'", urls.HD1080, retrieved.URLs.HD1080)
		}

		if retrieved.URLs.HD720 != urls.HD720 {
			t.Errorf("Expected HD720 URL '%s', got '%s'", urls.HD720, retrieved.URLs.HD720)
		}
	})

	t.Run("Update Transcode Job Status", func(t *testing.T) {
		// Create video and job
		video := &models.Video{
			Title:    "Update Job Test",
			Filename: "update_job.mp4",
			Format:   "mp4",
			Status:   models.VideoStatusQueued,
		}

		err := videoRepo.Create(video)
		if err != nil {
			t.Fatalf("Failed to create video: %v", err)
		}

		job := &models.TranscodeJob{
			VideoID:       video.ID,
			GoogleJobID:   "job-update-test",
			Status:        models.TranscodeJobStatusPending,
			GoogleJobName: "projects/test/locations/us-central1/jobs/job-update-test",
			Location:      "us-central1",
		}

		err = repo.Create(job)
		if err != nil {
			t.Fatalf("Failed to create transcode job: %v", err)
		}

		// Update job status to running with URLs
		job.Status = models.TranscodeJobStatusRunning
		job.Progress = 25
		job.URLs = models.TranscodedURLs{
			HD1080: "gs://bucket/output_1080p.mp4",
			SD480:  "gs://bucket/output_480p.mp4",
		}
		job.UpdatedAt = time.Now()

		err = repo.Update(job)
		if err != nil {
			t.Fatalf("Failed to update transcode job: %v", err)
		}

		// Verify update
		updated, err := repo.GetByVideoID(video.ID)
		if err != nil {
			t.Fatalf("Failed to retrieve updated job: %v", err)
		}

		if updated.Status != models.TranscodeJobStatusRunning {
			t.Errorf("Expected status '%s', got '%s'", models.TranscodeJobStatusRunning, updated.Status)
		}

		if updated.Progress != 25 {
			t.Errorf("Expected progress 25, got %d", updated.Progress)
		}

		// Verify URLs were updated correctly
		if updated.URLs.HD1080 != job.URLs.HD1080 {
			t.Errorf("Expected HD1080 URL '%s', got '%s'", job.URLs.HD1080, updated.URLs.HD1080)
		}

		if updated.URLs.SD480 != job.URLs.SD480 {
			t.Errorf("Expected SD480 URL '%s', got '%s'", job.URLs.SD480, updated.URLs.SD480)
		}
	})
}
