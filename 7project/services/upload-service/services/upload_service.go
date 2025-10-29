package services

import (
	"context"
	"fmt"
	"log"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"upload/config"
	"upload/models"
	"upload/repositories"
)

type UploadService interface {
	UploadVideo(ctx context.Context, userID string, file *multipart.FileHeader, title, description string, isPublic bool) (*models.Video, error)
	GetVideo(ctx context.Context, videoID string) (*models.Video, error)
	GetUserVideos(ctx context.Context, userID string) ([]*models.Video, error)
	GetPublicVideos(ctx context.Context) ([]*models.Video, error)
	GetAllVideos(ctx context.Context, userID string) ([]*models.Video, error)
	DeleteVideo(ctx context.Context, videoID, userID string) error
	UpdateVideoStatus(ctx context.Context, videoID string, status models.VideoStatus) error
	GetVideoStreamURLs(ctx context.Context, videoID string) (*models.TranscodedURLs, error)
	GenerateThumbnailURL(ctx context.Context, video *models.Video) error
	GenerateThumbnailURLs(ctx context.Context, videos []*models.Video) error
}

type uploadService struct {
	videoRepo         repositories.VideoRepository
	transcodeRepo     repositories.TranscodeJobRepository
	storageService    StorageService
	transcoderService TranscoderService
	config            *config.Config
}

func NewUploadService(
	videoRepo repositories.VideoRepository,
	transcodeRepo repositories.TranscodeJobRepository,
	storageService StorageService,
	transcoderService TranscoderService,
	cfg *config.Config,
) UploadService {
	return &uploadService{
		videoRepo:         videoRepo,
		transcodeRepo:     transcodeRepo,
		storageService:    storageService,
		transcoderService: transcoderService,
		config:            cfg,
	}
}

func (s *uploadService) UploadVideo(ctx context.Context, userID string, file *multipart.FileHeader, title, description string, isPublic bool) (*models.Video, error) {
	// Validate file
	if err := s.validateFile(file); err != nil {
		return nil, fmt.Errorf("file validation failed: %w", err)
	}

	// Open the uploaded file
	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open uploaded file: %w", err)
	}
	defer src.Close()

	// Generate unique filename
	filename := s.storageService.GenerateUniqueFileName(file.Filename, userID)

	// Upload to Google Cloud Storage
	originalURL, err := s.storageService.UploadFile(ctx, filename, src, "video/*")
	if err != nil {
		return nil, fmt.Errorf("failed to upload file to storage: %w", err)
	}

	// Create video record
	video := &models.Video{
		UserID:      userID,
		Title:       title,
		Description: description,
		Filename:    file.Filename,
		OriginalURL: originalURL,
		Status:      models.VideoStatusQueued,
		FileSize:    file.Size,
		Format:      strings.ToLower(filepath.Ext(file.Filename)[1:]), // Remove the dot
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		IsPublic:    isPublic,
	}

	// Save video to database
	if err := s.videoRepo.Create(video); err != nil {
		// Clean up uploaded file if database save fails
		s.storageService.DeleteFile(ctx, filename)
		return nil, fmt.Errorf("failed to save video metadata: %w", err)
	}

	// Start transcoding process asynchronously
	go s.startTranscoding(context.Background(), video)

	return video, nil
}

func (s *uploadService) GetVideo(ctx context.Context, videoID string) (*models.Video, error) {
	return s.videoRepo.GetWithTranscodeJob(videoID)
}

func (s *uploadService) GetUserVideos(ctx context.Context, userID string) ([]*models.Video, error) {
	return s.videoRepo.GetByUserID(userID)
}

func (s *uploadService) GetPublicVideos(ctx context.Context) ([]*models.Video, error) {
	return s.videoRepo.GetPublicVideos()
}

func (s *uploadService) GetAllVideos(ctx context.Context, userID string) ([]*models.Video, error) {
	return s.videoRepo.GetAllPublicAndUserVideos(userID)
}

func (s *uploadService) DeleteVideo(ctx context.Context, videoID, userID string) error {
	// Get video to verify ownership
	video, err := s.videoRepo.GetByID(videoID)
	if err != nil {
		return fmt.Errorf("video not found: %w", err)
	}

	// Check ownership
	if video.UserID != userID {
		return fmt.Errorf("unauthorized: user does not own this video")
	}

	// Cancel transcoding job if running
	transcodeJob, err := s.transcodeRepo.GetByVideoID(videoID)
	if err == nil && !transcodeJob.IsCompleted() {
		if err := s.transcoderService.CancelJob(ctx, transcodeJob.GoogleJobName); err != nil {
			// Log error but continue with deletion
			fmt.Printf("Warning: failed to cancel transcoding job: %v\n", err)
		}
	}

	// Delete files from storage
	if video.OriginalURL != "" {
		// Extract filename from URL
		filename := strings.TrimPrefix(video.OriginalURL, fmt.Sprintf("gs://%s/", s.config.GoogleBucketName))
		if err := s.storageService.DeleteFile(ctx, filename); err != nil {
			// Log error but continue with deletion
			fmt.Printf("Warning: failed to delete original file: %v\n", err)
		}
	}

	// Delete transcoded files
	if transcodeJob != nil {
		s.deleteTranscodedFiles(ctx, videoID)
	}

	// Delete from database
	if err := s.videoRepo.Delete(videoID); err != nil {
		return fmt.Errorf("failed to delete video from database: %w", err)
	}

	return nil
}

func (s *uploadService) UpdateVideoStatus(ctx context.Context, videoID string, status models.VideoStatus) error {
	video, err := s.videoRepo.GetByID(videoID)
	if err != nil {
		return fmt.Errorf("video not found: %w", err)
	}

	video.Status = status
	video.UpdatedAt = time.Now()

	return s.videoRepo.Update(video)
}

func (s *uploadService) validateFile(file *multipart.FileHeader) error {
	// Check file size
	if file.Size > s.config.MaxFileSize {
		return fmt.Errorf("file size %d bytes exceeds maximum allowed size of %d bytes", file.Size, s.config.MaxFileSize)
	}

	// Check file format
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !s.isAllowedFormat(ext) {
		return fmt.Errorf("file format %s is not allowed. Allowed formats: %v", ext, s.config.AllowedFormats)
	}

	return nil
}

func (s *uploadService) isAllowedFormat(ext string) bool {
	for _, allowedExt := range s.config.AllowedFormats {
		if ext == allowedExt {
			return true
		}
	}
	return false
}

func (s *uploadService) startTranscoding(ctx context.Context, video *models.Video) {
	// Create transcoding job
	transcodeJob, err := s.transcoderService.CreateTranscodeJob(ctx, video)
	if err != nil {
		fmt.Printf("Error creating transcoding job for video %s: %v\n", video.ID, err)
		s.UpdateVideoStatus(ctx, video.ID, models.VideoStatusFailed)
		return
	}

	// Save transcoding job to database
	if err := s.transcodeRepo.Create(transcodeJob); err != nil {
		fmt.Printf("Error saving transcoding job for video %s: %v\n", video.ID, err)
		s.UpdateVideoStatus(ctx, video.ID, models.VideoStatusFailed)
		return
	}

	// Update video status to processing
	s.UpdateVideoStatus(ctx, video.ID, models.VideoStatusProcessing)

	fmt.Printf("Transcoding job created for video %s: %s\n", video.ID, transcodeJob.GoogleJobID)
}

func (s *uploadService) deleteTranscodedFiles(ctx context.Context, videoID string) {
	// This would delete all transcoded files for a video
	// The exact implementation depends on how you organize transcoded files in storage
	basePath := fmt.Sprintf("transcoded/%s/", videoID)

	// In a real implementation, you would list all objects with this prefix and delete them
	// For now, we'll just log the action
	fmt.Printf("Would delete transcoded files at path: %s\n", basePath)
}

func (s *uploadService) GetVideoStreamURLs(ctx context.Context, videoID string) (*models.TranscodedURLs, error) {
	// Get video with transcode job
	video, err := s.videoRepo.GetWithTranscodeJob(videoID)
	if err != nil {
		return nil, fmt.Errorf("video not found: %w", err)
	}

	// Check if video is ready
	if video.Status != models.VideoStatusReady {
		return nil, fmt.Errorf("video is not ready for streaming, current status: %s", video.Status)
	}

	// Check if transcode job exists
	if video.TranscodeJob == nil {
		return nil, fmt.Errorf("transcode job not found for video")
	}

	// Use the stored GCS paths from the transcode job
	storedURLs := video.TranscodeJob.URLs

	// Generate fresh signed URLs for all available qualities (24 hour expiration)
	expiration := 24 * time.Hour
	signedURLs := &models.TranscodedURLs{}

	// Generate signed URL for each available quality
	if storedURLs.HD1080 != "" {
		if url, err := s.storageService.GetSignedURL(ctx, storedURLs.HD1080, expiration); err == nil {
			signedURLs.HD1080 = url
		} else {
			fmt.Printf("Warning: failed to generate 1080p URL: %v\n", err)
		}
	}

	if storedURLs.HD720 != "" {
		if url, err := s.storageService.GetSignedURL(ctx, storedURLs.HD720, expiration); err == nil {
			signedURLs.HD720 = url
		} else {
			fmt.Printf("Warning: failed to generate 720p URL: %v\n", err)
		}
	}

	if storedURLs.SD480 != "" {
		if url, err := s.storageService.GetSignedURL(ctx, storedURLs.SD480, expiration); err == nil {
			signedURLs.SD480 = url
		} else {
			fmt.Printf("Warning: failed to generate 480p URL: %v\n", err)
		}
	}

	if storedURLs.SD360 != "" {
		if url, err := s.storageService.GetSignedURL(ctx, storedURLs.SD360, expiration); err == nil {
			signedURLs.SD360 = url
		} else {
			fmt.Printf("Warning: failed to generate 360p URL: %v\n", err)
		}
	}

	if storedURLs.Thumbnail != "" {
		if url, err := s.storageService.GetSignedURL(ctx, storedURLs.Thumbnail, expiration); err == nil {
			signedURLs.Thumbnail = url
		} else {
			fmt.Printf("Warning: failed to generate thumbnail URL: %v\n", err)
		}
	}

	// Ensure at least one quality is available
	if signedURLs.HD1080 == "" && signedURLs.HD720 == "" &&
		signedURLs.SD480 == "" && signedURLs.SD360 == "" {
		return nil, fmt.Errorf("no video streams available for this video")
	}

	return signedURLs, nil
}

// GenerateThumbnailURL generates a pre-signed URL for a video's thumbnail with 7-day expiration
func (s *uploadService) GenerateThumbnailURL(ctx context.Context, video *models.Video) error {
	if video == nil {
		return fmt.Errorf("video cannot be nil")
	}

	// Only generate thumbnail URL if video is ready and has a thumbnail path
	if video.Status != models.VideoStatusReady || video.ThumbnailURL == "" {
		return nil // Not an error, just skip
	}

	// Generate signed URL with 7-day expiration
	expiration := 7 * 24 * time.Hour

	signedURL, err := s.storageService.GetSignedURL(ctx, video.ThumbnailURL, expiration)
	if err != nil {
		log.Printf("Warning: failed to generate thumbnail URL for video %s: %v", video.ID, err)
		return nil // Don't fail the entire request if thumbnail URL generation fails
	}

	// Update the video's thumbnail URL with the signed URL
	video.ThumbnailURL = signedURL
	return nil
}

// GenerateThumbnailURLs generates pre-signed URLs for multiple videos' thumbnails with 7-day expiration
func (s *uploadService) GenerateThumbnailURLs(ctx context.Context, videos []*models.Video) error {
	if videos == nil {
		return nil
	}

	// Generate signed URLs for all videos' thumbnails
	for _, video := range videos {
		if err := s.GenerateThumbnailURL(ctx, video); err != nil {
			// Log error but continue processing other videos
			log.Printf("Error generating thumbnail URL for video %s: %v", video.ID, err)
		}
	}

	return nil
}
