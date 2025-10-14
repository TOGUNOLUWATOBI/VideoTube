package integration

import (
	"context"
	"os"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"upload/models"
	"upload/repositories"
)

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
	// Use test database configuration
	databaseURL := "postgres://upload_user:upload_password@localhost:5432/upload_test_db?sslmode=disable"

	var err error
	testDB, err = gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
	if err != nil {
		// Skip integration tests if database is not available
		return
	}

	// Auto-migrate test tables
	testDB.AutoMigrate(&models.Video{}, &models.TranscodeJob{})
}

func cleanupTestDB() {
	if testDB != nil {
		// Clean up test data
		testDB.Exec("DELETE FROM transcode_jobs")
		testDB.Exec("DELETE FROM videos")
	}
}

func TestVideoRepository_Integration(t *testing.T) {
	if testDB == nil {
		t.Skip("Database not available for integration tests")
	}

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
	if testDB == nil {
		t.Skip("Database not available for integration tests")
	}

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

		// Create transcode job
		job := &models.TranscodeJob{
			VideoID:       video.ID,
			GoogleJobID:   "job-integration-test",
			Status:        models.TranscodeJobStatusPending,
			GoogleJobName: "projects/test/locations/us-central1/jobs/job-integration-test",
			Location:      "us-central1",
			Progress:      0,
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

		// Update job status to running
		job.Status = models.TranscodeJobStatusRunning
		job.Progress = 25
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
	})
}
