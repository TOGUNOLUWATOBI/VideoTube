package unit

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime/multipart"
	"testing"

	"github.com/google/uuid"
	"upload/models"
	"upload/services"
)

// Mock implementations for testing
type mockStorageService struct {
	shouldFail bool
}

func (m *mockStorageService) UploadFile(ctx context.Context, file io.Reader, fileName, contentType string) (string, error) {
	if m.shouldFail {
		return "", errors.New("upload failed")
	}
	return "gs://test-bucket/uploads/" + fileName, nil
}

func (m *mockStorageService) DeleteFile(ctx context.Context, gsPath string) error {
	if m.shouldFail {
		return errors.New("delete failed")
	}
	return nil
}

func (m *mockStorageService) GetSignedURL(ctx context.Context, gsPath string) (string, error) {
	if m.shouldFail {
		return "", errors.New("signed URL failed")
	}
	return "https://storage.googleapis.com/signed-url", nil
}

type mockTranscoderService struct {
	shouldFail bool
}

func (m *mockTranscoderService) CreateTranscodeJob(ctx context.Context, inputGSPath, outputGSPath string) (string, error) {
	if m.shouldFail {
		return "", errors.New("transcoding failed")
	}
	return "job-12345", nil
}

type mockVideoRepository struct {
	shouldFail bool
	videos     map[uuid.UUID]*models.Video
}

func (m *mockVideoRepository) Create(ctx context.Context, video *models.Video) error {
	if m.shouldFail {
		return errors.New("database error")
	}
	if m.videos == nil {
		m.videos = make(map[uuid.UUID]*models.Video)
	}
	m.videos[video.ID] = video
	return nil
}

func (m *mockVideoRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Video, error) {
	if m.shouldFail {
		return nil, errors.New("database error")
	}
	video, exists := m.videos[id]
	if !exists {
		return nil, errors.New("video not found")
	}
	return video, nil
}

func (m *mockVideoRepository) Update(ctx context.Context, video *models.Video) error {
	if m.shouldFail {
		return errors.New("database error")
	}
	m.videos[video.ID] = video
	return nil
}

func (m *mockVideoRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]*models.Video, error) {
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

func (m *mockVideoRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if m.shouldFail {
		return errors.New("database error")
	}
	delete(m.videos, id)
	return nil
}

type mockTranscodeRepository struct {
	shouldFail bool
	jobs       map[uuid.UUID]*models.TranscodeJob
}

func (m *mockTranscodeRepository) Create(ctx context.Context, job *models.TranscodeJob) error {
	if m.shouldFail {
		return errors.New("database error")
	}
	if m.jobs == nil {
		m.jobs = make(map[uuid.UUID]*models.TranscodeJob)
	}
	m.jobs[job.ID] = job
	return nil
}

func (m *mockTranscodeRepository) GetByVideoID(ctx context.Context, videoID uuid.UUID) (*models.TranscodeJob, error) {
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

func (m *mockTranscodeRepository) Update(ctx context.Context, job *models.TranscodeJob) error {
	if m.shouldFail {
		return errors.New("database error")
	}
	m.jobs[job.ID] = job
	return nil
}

func TestUploadService(t *testing.T) {
	t.Run("Successful Upload", func(t *testing.T) {
		// Setup mocks
		storageService := &mockStorageService{}
		transcoderService := &mockTranscoderService{}
		videoRepo := &mockVideoRepository{}
		transcodeRepo := &mockTranscodeRepository{}

		uploadService := services.NewUploadService(videoRepo, transcodeRepo, storageService, transcoderService)

		// Create a test file
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		fileWriter, _ := writer.CreateFormFile("video", "test.mp4")
		fileWriter.Write([]byte("fake video content"))
		writer.Close()

		// Test upload
		userID := uuid.New()
		video, err := uploadService.UploadVideo(context.Background(), userID, "Test Video", "Test Description", fileWriter, "test.mp4", "video/mp4", 1000)

		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if video == nil {
			t.Error("Expected video to be created")
		}

		if video.Title != "Test Video" {
			t.Errorf("Expected title 'Test Video', got '%s'", video.Title)
		}
	})

	t.Run("Upload Failure - Storage Error", func(t *testing.T) {
		// Setup mocks with failure
		storageService := &mockStorageService{shouldFail: true}
		transcoderService := &mockTranscoderService{}
		videoRepo := &mockVideoRepository{}
		transcodeRepo := &mockTranscodeRepository{}

		uploadService := services.NewUploadService(videoRepo, transcodeRepo, storageService, transcoderService)

		// Create a test file
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		fileWriter, _ := writer.CreateFormFile("video", "test.mp4")
		fileWriter.Write([]byte("fake video content"))
		writer.Close()

		// Test upload
		userID := uuid.New()
		video, err := uploadService.UploadVideo(context.Background(), userID, "Test Video", "Test Description", fileWriter, "test.mp4", "video/mp4", 1000)

		if err == nil {
			t.Error("Expected error due to storage failure")
		}

		if video != nil {
			t.Error("Expected no video to be created on failure")
		}
	})

	t.Run("Get Video By ID", func(t *testing.T) {
		videoRepo := &mockVideoRepository{}
		transcodeRepo := &mockTranscodeRepository{}

		uploadService := services.NewUploadService(videoRepo, transcodeRepo, nil, nil)

		// Create a test video
		testVideo := &models.Video{
			ID:     uuid.New(),
			UserID: uuid.New(),
			Title:  "Test Video",
		}
		videoRepo.Create(context.Background(), testVideo)

		// Test get video
		video, err := uploadService.GetVideo(context.Background(), testVideo.ID)

		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if video.ID != testVideo.ID {
			t.Errorf("Expected video ID %v, got %v", testVideo.ID, video.ID)
		}
	})
}
