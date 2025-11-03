package unit

import (
	"context"
	"errors"
	"upload/config"

	"testing"

	"upload/models"
	"upload/services"

	"github.com/google/uuid"
)

// Mock implementations for testing
type mockVideoRepository struct {
	shouldFail bool
	videos     map[string]*models.Video
}

func (m *mockVideoRepository) Create(video *models.Video) error {
	if m.shouldFail {
		return errors.New("database error")
	}
	if m.videos == nil {
		m.videos = make(map[string]*models.Video)
	}
	if video.ID == "" {
		video.ID = uuid.New().String()
	}
	m.videos[video.ID] = video
	return nil
}

func (m *mockVideoRepository) GetByID(id string) (*models.Video, error) {
	if m.shouldFail {
		return nil, errors.New("database error")
	}
	video, exists := m.videos[id]
	if !exists {
		return nil, errors.New("video not found")
	}
	return video, nil
}

func (m *mockVideoRepository) Update(video *models.Video) error {
	if m.shouldFail {
		return errors.New("database error")
	}
	m.videos[video.ID] = video
	return nil
}

func (m *mockVideoRepository) GetByUserID(userID string) ([]*models.Video, error) {
	if m.shouldFail {
		return nil, errors.New("database error")
	}
	var videos []*models.Video
	for _, video := range m.videos {
		if video.UserID == userID {
			videos = append(videos, video)
		}
	}
	return videos, nil
}

func (m *mockVideoRepository) Delete(id string) error {
	if m.shouldFail {
		return errors.New("database error")
	}
	delete(m.videos, id)
	return nil
}

func (m *mockVideoRepository) GetWithTranscodeJob(id string) (*models.Video, error) {
	return m.GetByID(id)
}

func (m *mockVideoRepository) GetAllPublicAndUserVideos(userID string) ([]*models.Video, error) {
	if m.shouldFail {
		return nil, errors.New("database error")
	}
	var videos []*models.Video
	for _, video := range m.videos {
		if video.IsPublic || video.UserID == userID {
			videos = append(videos, video)
		}
	}
	return videos, nil
}

func (m *mockVideoRepository) GetPublicVideos() ([]*models.Video, error) {
	if m.shouldFail {
		return nil, errors.New("database error")
	}
	var videos []*models.Video
	for _, video := range m.videos {
		if video.IsPublic {
			videos = append(videos, video)
		}
	}
	return videos, nil
}

type mockTranscodeRepository struct {
	shouldFail bool
	jobs       map[string]*models.TranscodeJob
}

func (m *mockTranscodeRepository) Create(job *models.TranscodeJob) error {
	if m.shouldFail {
		return errors.New("database error")
	}
	if m.jobs == nil {
		m.jobs = make(map[string]*models.TranscodeJob)
	}
	if job.ID == "" {
		job.ID = uuid.New().String()
	}
	m.jobs[job.ID] = job
	return nil
}

func (m *mockTranscodeRepository) GetByVideoID(videoID string) (*models.TranscodeJob, error) {
	if m.shouldFail {
		return nil, errors.New("database error")
	}
	for _, job := range m.jobs {
		if job.VideoID == videoID {
			return job, nil
		}
	}
	return nil, errors.New("job not found")
}

func (m *mockTranscodeRepository) Update(job *models.TranscodeJob) error {
	if m.shouldFail {
		return errors.New("database error")
	}
	m.jobs[job.ID] = job
	return nil
}

func (m *mockTranscodeRepository) GetByID(id string) (*models.TranscodeJob, error) {
	if m.shouldFail {
		return nil, errors.New("database error")
	}
	job, exists := m.jobs[id]
	if !exists {
		return nil, errors.New("job not found")
	}
	return job, nil
}

func (m *mockTranscodeRepository) GetByGoogleJobName(googleJobName string) (*models.TranscodeJob, error) {
	if m.shouldFail {
		return nil, errors.New("database error")
	}
	for _, job := range m.jobs {
		if job.GoogleJobName == googleJobName {
			return job, nil
		}
	}
	return nil, errors.New("job not found")
}

func (m *mockTranscodeRepository) GetByGoogleJobID(googleJobID string) (*models.TranscodeJob, error) {
	if m.shouldFail {
		return nil, errors.New("database error")
	}
	for _, job := range m.jobs {
		if job.GoogleJobID == googleJobID {
			return job, nil
		}
	}
	return nil, errors.New("job not found")
}

func (m *mockTranscodeRepository) Delete(id string) error {
	if m.shouldFail {
		return errors.New("database error")
	}
	delete(m.jobs, id)
	return nil
}

func (m *mockTranscodeRepository) GetPendingJobs() ([]*models.TranscodeJob, error) {
	if m.shouldFail {
		return nil, errors.New("database error")
	}
	var pendingJobs []*models.TranscodeJob
	for _, job := range m.jobs {
		if job.Status == models.TranscodeJobStatusPending {
			pendingJobs = append(pendingJobs, job)
		}
	}
	return pendingJobs, nil
}

func getTestConfig() *config.Config {
	return &config.Config{
		MaxFileSize:      10 * 1024 * 1024, // 10MB
		AllowedFormats:   []string{".mp4", ".avi", ".mov"},
		GoogleBucketName: "test-bucket",
	}
}

func TestUploadService(t *testing.T) {
	// Note: Upload method tests are skipped due to complexity of mocking multipart.FileHeader.Open()
	// The current tests cover the main business logic methods that don't require file I/O

	t.Run("Get Video By ID", func(t *testing.T) {
		videoRepo := &mockVideoRepository{}
		transcodeRepo := &mockTranscodeRepository{}

		// Use test configuration
		cfg := getTestConfig()
		uploadService := services.NewUploadService(videoRepo, transcodeRepo, nil, nil, cfg)

		// Create a test video
		testVideo := &models.Video{
			ID:     uuid.New().String(),
			UserID: uuid.New().String(),
			Title:  "Test Video",
		}
		if err := videoRepo.Create(testVideo); err != nil {
			t.Fatalf("Failed to create test video: %v", err)
		}

		// Test get video
		video, err := uploadService.GetVideo(context.Background(), testVideo.ID)

		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if video.ID != testVideo.ID {
			t.Errorf("Expected video ID %v, got %v", testVideo.ID, video.ID)
		}
	})

	t.Run("Get User Videos", func(t *testing.T) {
		videoRepo := &mockVideoRepository{}
		transcodeRepo := &mockTranscodeRepository{}

		// Use test configuration
		cfg := getTestConfig()
		uploadService := services.NewUploadService(videoRepo, transcodeRepo, nil, nil, cfg)

		userID := uuid.New().String()

		// Create test videos
		video1 := &models.Video{
			ID:     uuid.New().String(),
			UserID: userID,
			Title:  "Test Video 1",
		}
		video2 := &models.Video{
			ID:     uuid.New().String(),
			UserID: userID,
			Title:  "Test Video 2",
		}

		if err := videoRepo.Create(video1); err != nil {
			t.Fatalf("Failed to create test video 1: %v", err)
		}
		if err := videoRepo.Create(video2); err != nil {
			t.Fatalf("Failed to create test video 2: %v", err)
		}

		// Test get user videos
		videos, err := uploadService.GetUserVideos(context.Background(), userID)

		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if len(videos) != 2 {
			t.Errorf("Expected 2 videos, got %d", len(videos))
		}
	})

	t.Run("Update Video Status", func(t *testing.T) {
		videoRepo := &mockVideoRepository{}
		transcodeRepo := &mockTranscodeRepository{}

		// Use test configuration
		cfg := getTestConfig()
		uploadService := services.NewUploadService(videoRepo, transcodeRepo, nil, nil, cfg)

		// Create a test video
		testVideo := &models.Video{
			ID:     uuid.New().String(),
			UserID: uuid.New().String(),
			Title:  "Test Video",
			Status: models.VideoStatusQueued,
		}
		if err := videoRepo.Create(testVideo); err != nil {
			t.Fatalf("Failed to create test video: %v", err)
		}

		// Test update status
		err := uploadService.UpdateVideoStatus(context.Background(), testVideo.ID, models.VideoStatusProcessing)

		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		// Verify the status was updated
		updatedVideo, err := videoRepo.GetByID(testVideo.ID)
		if err != nil {
			t.Errorf("Expected no error getting updated video, got %v", err)
		}

		if updatedVideo.Status != models.VideoStatusProcessing {
			t.Errorf("Expected status %v, got %v", models.VideoStatusProcessing, updatedVideo.Status)
		}
	})
}
