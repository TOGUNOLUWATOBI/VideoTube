package services

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	transcoder "cloud.google.com/go/video/transcoder/apiv1"
	"cloud.google.com/go/video/transcoder/apiv1/transcoderpb"
	"google.golang.org/api/option"
	"google.golang.org/protobuf/types/known/durationpb"
	"upload/models"
)

// TranscoderService interface for video transcoding operations
type TranscoderService interface {
	CreateTranscodeJob(ctx context.Context, video *models.Video) (*models.TranscodeJob, error)
	GetJobStatus(ctx context.Context, jobName string) (models.TranscodeJobStatus, error)
	CancelJob(ctx context.Context, jobName string) error
}

type transcoderService struct {
	client     *transcoder.Client
	projectID  string
	location   string
	bucketName string
}

// NewTranscoderService creates a new transcoder service
func NewTranscoderService(projectID, location, credentialsPath string) (TranscoderService, error) {
	ctx := context.Background()

	var client *transcoder.Client
	var err error

	// Check if service account key JSON is provided as environment variable
	serviceAccountJSON := os.Getenv("GOOGLE_APPLICATION_CREDENTIALS_JSON")
	if serviceAccountJSON != "" {
		// Use credentials from environment variable
		credsJSON := []byte(serviceAccountJSON)
		client, err = transcoder.NewClient(ctx, option.WithCredentialsJSON(credsJSON))
	} else {
		// Use application default credentials (for local development with gcloud auth)
		client, err = transcoder.NewClient(ctx)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to create transcoder client: %w", err)
	}

	return &transcoderService{
		client:    client,
		projectID: projectID,
		location:  location,
	}, nil
}

// CreateTranscodeJob creates a new transcoding job for the video with multiple quality outputs
func (s *transcoderService) CreateTranscodeJob(ctx context.Context, video *models.Video) (*models.TranscodeJob, error) {
	bucketName := s.getBucketFromURL(video.OriginalURL)
	outputURIPrefix := fmt.Sprintf("gs://%s/transcoded/%s/", bucketName, video.ID)

	log.Printf("Creating transcoding job for video %s with output URI: %s", video.ID, outputURIPrefix)

	// Build job configuration with multiple quality outputs
	parent := fmt.Sprintf("projects/%s/locations/%s", s.projectID, s.location)

	req := &transcoderpb.CreateJobRequest{
		Parent: parent,
		Job: &transcoderpb.Job{
			InputUri:  video.OriginalURL,
			OutputUri: outputURIPrefix,
			JobConfig: &transcoderpb.Job_Config{
				Config: &transcoderpb.JobConfig{
					// Define multiple elementary streams for different qualities
					ElementaryStreams: []*transcoderpb.ElementaryStream{
						// Video streams for different resolutions
						{
							Key: "video-stream-1080p",
							ElementaryStream: &transcoderpb.ElementaryStream_VideoStream{
								VideoStream: &transcoderpb.VideoStream{
									CodecSettings: &transcoderpb.VideoStream_H264{
										H264: &transcoderpb.VideoStream_H264CodecSettings{
											BitrateBps:   8000000, // 8 Mbps
											FrameRate:    30,
											HeightPixels: 1080,
											WidthPixels:  1920,
										},
									},
								},
							},
						},
						{
							Key: "video-stream-720p",
							ElementaryStream: &transcoderpb.ElementaryStream_VideoStream{
								VideoStream: &transcoderpb.VideoStream{
									CodecSettings: &transcoderpb.VideoStream_H264{
										H264: &transcoderpb.VideoStream_H264CodecSettings{
											BitrateBps:   5000000, // 5 Mbps
											FrameRate:    30,
											HeightPixels: 720,
											WidthPixels:  1280,
										},
									},
								},
							},
						},
						{
							Key: "video-stream-480p",
							ElementaryStream: &transcoderpb.ElementaryStream_VideoStream{
								VideoStream: &transcoderpb.VideoStream{
									CodecSettings: &transcoderpb.VideoStream_H264{
										H264: &transcoderpb.VideoStream_H264CodecSettings{
											BitrateBps:   2500000, // 2.5 Mbps
											FrameRate:    30,
											HeightPixels: 480,
											WidthPixels:  854,
										},
									},
								},
							},
						},
						{
							Key: "video-stream-360p",
							ElementaryStream: &transcoderpb.ElementaryStream_VideoStream{
								VideoStream: &transcoderpb.VideoStream{
									CodecSettings: &transcoderpb.VideoStream_H264{
										H264: &transcoderpb.VideoStream_H264CodecSettings{
											BitrateBps:   1000000, // 1 Mbps
											FrameRate:    30,
											HeightPixels: 360,
											WidthPixels:  640,
										},
									},
								},
							},
						},
						// Audio stream (same for all qualities)
						{
							Key: "audio-stream",
							ElementaryStream: &transcoderpb.ElementaryStream_AudioStream{
								AudioStream: &transcoderpb.AudioStream{
									Codec:           "aac",
									BitrateBps:      128000, // 128 kbps
									ChannelCount:    2,
									SampleRateHertz: 48000,
								},
							},
						},
					},
					// Define mux streams (combine video + audio)
					MuxStreams: []*transcoderpb.MuxStream{
						{
							Key:               "1080p",
							Container:         "mp4",
							ElementaryStreams: []string{"video-stream-1080p", "audio-stream"},
							FileName:          "video_1080p.mp4",
						},
						{
							Key:               "720p",
							Container:         "mp4",
							ElementaryStreams: []string{"video-stream-720p", "audio-stream"},
							FileName:          "video_720p.mp4",
						},
						{
							Key:               "480p",
							Container:         "mp4",
							ElementaryStreams: []string{"video-stream-480p", "audio-stream"},
							FileName:          "video_480p.mp4",
						},
						{
							Key:               "360p",
							Container:         "mp4",
							ElementaryStreams: []string{"video-stream-360p", "audio-stream"},
							FileName:          "video_360p.mp4",
						},
					},
					SpriteSheets: []*transcoderpb.SpriteSheet{
						{
							FilePrefix:         "thumbnail", // This will output a file named 'thumbnail0000000000.jpeg'
							SpriteWidthPixels:  1280,
							SpriteHeightPixels: 720,
							ExtractionStrategy: &transcoderpb.SpriteSheet_TotalCount{
								TotalCount: 1, // We only want one high-quality thumbnail
							},
							// Optional: Grab from 1 second in to avoid black start frames
							StartTimeOffset: &durationpb.Duration{Seconds: 1},
						},
					},
				},
			},
		},
	}

	// Create the job
	response, err := s.client.CreateJob(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to create transcoder job: %w", err)
	}

	log.Printf("Transcoder job created successfully: %s", response.Name)

	// Build output URLs based on the job configuration
	urls := models.TranscodedURLs{
		HD1080: fmt.Sprintf("%svideo_1080p.mp4", outputURIPrefix),
		HD720:  fmt.Sprintf("%svideo_720p.mp4", outputURIPrefix),
		SD480:  fmt.Sprintf("%svideo_480p.mp4", outputURIPrefix),
		SD360:  fmt.Sprintf("%svideo_360p.mp4", outputURIPrefix),
	}

	// Create our transcode job model
	job := &models.TranscodeJob{
		VideoID:       video.ID,
		GoogleJobID:   extractJobID(response.Name),
		Status:        mapGoogleJobState(response.State),
		GoogleJobName: response.Name,
		Location:      s.location,
		Progress:      0,
		URLs:          urls,
	}

	return job, nil
}

// GetJobStatus retrieves the status of a transcoding job from Google Cloud
func (s *transcoderService) GetJobStatus(ctx context.Context, jobName string) (models.TranscodeJobStatus, error) {
	req := &transcoderpb.GetJobRequest{
		Name: jobName,
	}

	job, err := s.client.GetJob(ctx, req)
	if err != nil {
		return "", fmt.Errorf("failed to get job status: %w", err)
	}

	log.Printf("Job %s current state: %s", jobName, job.State.String())

	return mapGoogleJobState(job.State), nil
}

// CancelJob cancels a running transcoding job
func (s *transcoderService) CancelJob(ctx context.Context, jobName string) error {
	req := &transcoderpb.DeleteJobRequest{
		Name: jobName,
	}

	err := s.client.DeleteJob(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to cancel job: %w", err)
	}

	log.Printf("Job %s cancelled successfully", jobName)
	return nil
}

// mapGoogleJobState maps Google Transcoder job state to our internal status
func mapGoogleJobState(state transcoderpb.Job_ProcessingState) models.TranscodeJobStatus {
	switch state {
	case transcoderpb.Job_PENDING:
		return models.TranscodeJobStatusPending
	case transcoderpb.Job_RUNNING:
		return models.TranscodeJobStatusRunning
	case transcoderpb.Job_SUCCEEDED:
		return models.TranscodeJobStatusSucceeded
	case transcoderpb.Job_FAILED:
		return models.TranscodeJobStatusFailed
	default:
		return models.TranscodeJobStatusPending
	}
}

// extractJobID extracts the job ID from the full job name
// Format: projects/{project}/locations/{location}/jobs/{job-id}
func extractJobID(jobName string) string {
	parts := strings.Split(jobName, "/")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return jobName
}

// getBucketFromURL extracts bucket name from GCS URL
func (s *transcoderService) getBucketFromURL(url string) string {
	if len(url) > 5 && url[:5] == "gs://" {
		remaining := url[5:]
		if idx := findSlash(remaining); idx > 0 {
			return remaining[:idx]
		}
		return remaining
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
