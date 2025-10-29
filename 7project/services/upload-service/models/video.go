package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// VideoStatus represents the status of a video
type VideoStatus string

const (
	VideoStatusQueued     VideoStatus = "queued"
	VideoStatusProcessing VideoStatus = "processing"
	VideoStatusReady      VideoStatus = "ready"
	VideoStatusFailed     VideoStatus = "failed"
)

// TranscodeJobStatus represents the status of a transcoding job
type TranscodeJobStatus string

const (
	TranscodeJobStatusPending   TranscodeJobStatus = "pending"
	TranscodeJobStatusRunning   TranscodeJobStatus = "running"
	TranscodeJobStatusSucceeded TranscodeJobStatus = "succeeded"
	TranscodeJobStatusFailed    TranscodeJobStatus = "failed"
	TranscodeJobStatusCancelled TranscodeJobStatus = "cancelled"
)

// Video represents a video file and its metadata
type Video struct {
	ID           string      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID       string      `gorm:"type:uuid;not null;index" json:"user_id"`
	Title        string      `gorm:"type:varchar(255);not null" json:"title"`
	Description  string      `gorm:"type:text" json:"description"`
	Filename     string      `gorm:"type:varchar(255);not null" json:"filename"`
	OriginalURL  string      `gorm:"type:varchar(500)" json:"original_url"`
	Status       VideoStatus `gorm:"type:varchar(50);default:'queued'" json:"status"`
	IsPublic     bool        `gorm:"not null" json:"is_public"`                        // Public by default (set in application code)
	ThumbnailURL string      `gorm:"type:varchar(500)" json:"thumbnail_url,omitempty"` // Thumbnail image URL

	// File metadata
	FileSize   int64  `gorm:"not null" json:"file_size"`
	Duration   int64  `json:"duration"` // in seconds
	Format     string `gorm:"type:varchar(50)" json:"format"`
	Resolution string `gorm:"type:varchar(50)" json:"resolution"`

	// Timestamps
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Relationships
	TranscodeJob *TranscodeJob `gorm:"foreignKey:VideoID" json:"transcode_job,omitempty"`
}

// TranscodeJob represents a Google Transcoder job
type TranscodeJob struct {
	ID          string             `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	VideoID     string             `gorm:"type:uuid;not null;uniqueIndex" json:"video_id"`
	GoogleJobID string             `gorm:"type:varchar(255);uniqueIndex" json:"google_job_id"`
	Status      TranscodeJobStatus `gorm:"type:varchar(50);default:'pending'" json:"status"`

	// Progress tracking
	Progress int    `gorm:"default:0" json:"progress"` // 0-100
	ErrorMsg string `gorm:"type:text" json:"error_msg,omitempty"`

	// Output URLs for different qualities
	URLs TranscodedURLs `gorm:"type:text" json:"urls,omitempty"`

	// Google Cloud specific
	GoogleJobName string `gorm:"type:varchar(500)" json:"google_job_name"`
	Location      string `gorm:"type:varchar(100)" json:"location"`

	// Timestamps
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	StartedAt  *time.Time `json:"started_at,omitempty"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`

	// Relationships
	Video *Video `gorm:"foreignKey:VideoID" json:"video,omitempty"`
}

// TranscodedURLs holds URLs for different video qualities
type TranscodedURLs struct {
	HD1080    string `json:"hd_1080,omitempty"`   // 1920x1080
	HD720     string `json:"hd_720,omitempty"`    // 1280x720
	SD480     string `json:"sd_480,omitempty"`    // 854x480
	SD360     string `json:"sd_360,omitempty"`    // 640x360
	Thumbnail string `json:"thumbnail,omitempty"` // Thumbnail image
}

// Scan implements sql.Scanner interface for reading from database
func (u *TranscodedURLs) Scan(value interface{}) error {
	if value == nil {
		*u = TranscodedURLs{}
		return nil
	}

	var data []byte
	switch v := value.(type) {
	case string:
		data = []byte(v)
	case []byte:
		data = v
	default:
		return fmt.Errorf("cannot scan %T into TranscodedURLs", value)
	}

	if len(data) == 0 {
		*u = TranscodedURLs{}
		return nil
	}

	return json.Unmarshal(data, u)
}

// Value implements driver.Valuer interface for writing to database
func (u TranscodedURLs) Value() (driver.Value, error) {
	if u == (TranscodedURLs{}) {
		return "{}", nil
	}

	data, err := json.Marshal(u)
	if err != nil {
		return nil, err
	}
	return string(data), nil
}

// BeforeCreate will set a UUID rather than relying on the database
func (v *Video) BeforeCreate(tx *gorm.DB) (err error) {
	if v.ID == "" {
		v.ID = uuid.New().String()
	}
	return
}

// BeforeCreate will set a UUID rather than relying on the database
func (tj *TranscodeJob) BeforeCreate(tx *gorm.DB) (err error) {
	if tj.ID == "" {
		tj.ID = uuid.New().String()
	}
	return
}

// IsCompleted returns true if the transcoding job is completed (succeeded or failed)
func (tj *TranscodeJob) IsCompleted() bool {
	return tj.Status == TranscodeJobStatusSucceeded || tj.Status == TranscodeJobStatusFailed || tj.Status == TranscodeJobStatusCancelled
}

// IsSuccessful returns true if the transcoding job completed successfully
func (tj *TranscodeJob) IsSuccessful() bool {
	return tj.Status == TranscodeJobStatusSucceeded
}

// GetBestQualityURL returns the highest quality available URL
func (urls *TranscodedURLs) GetBestQualityURL() string {
	if urls.HD1080 != "" {
		return urls.HD1080
	}
	if urls.HD720 != "" {
		return urls.HD720
	}
	if urls.SD480 != "" {
		return urls.SD480
	}
	return urls.SD360
}
