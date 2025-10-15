package repositories

import (
	"gorm.io/gorm"
	"upload/models"
)

type TranscodeJobRepository interface {
	Create(job *models.TranscodeJob) error
	GetByID(id string) (*models.TranscodeJob, error)
	GetByVideoID(videoID string) (*models.TranscodeJob, error)
	GetByGoogleJobID(googleJobID string) (*models.TranscodeJob, error)
	GetByGoogleJobName(googleJobName string) (*models.TranscodeJob, error)
	Update(job *models.TranscodeJob) error
	Delete(id string) error
	GetPendingJobs() ([]*models.TranscodeJob, error)
}

type transcodeJobRepository struct {
	db *gorm.DB
}

func NewTranscodeJobRepository(db *gorm.DB) TranscodeJobRepository {
	return &transcodeJobRepository{db: db}
}

func (r *transcodeJobRepository) Create(job *models.TranscodeJob) error {
	return r.db.Create(job).Error
}

func (r *transcodeJobRepository) GetByID(id string) (*models.TranscodeJob, error) {
	var job models.TranscodeJob
	err := r.db.Where("id = ?", id).First(&job).Error
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *transcodeJobRepository) GetByVideoID(videoID string) (*models.TranscodeJob, error) {
	var job models.TranscodeJob
	err := r.db.Where("video_id = ?", videoID).First(&job).Error
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *transcodeJobRepository) GetByGoogleJobID(googleJobID string) (*models.TranscodeJob, error) {
	var job models.TranscodeJob
	err := r.db.Where("google_job_id = ?", googleJobID).First(&job).Error
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *transcodeJobRepository) GetByGoogleJobName(googleJobName string) (*models.TranscodeJob, error) {
	var job models.TranscodeJob
	err := r.db.Where("google_job_name = ?", googleJobName).First(&job).Error
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *transcodeJobRepository) Update(job *models.TranscodeJob) error {
	return r.db.Save(job).Error
}

func (r *transcodeJobRepository) Delete(id string) error {
	return r.db.Delete(&models.TranscodeJob{}, "id = ?", id).Error
}

func (r *transcodeJobRepository) GetPendingJobs() ([]*models.TranscodeJob, error) {
	var jobs []*models.TranscodeJob
	err := r.db.Where("status IN ?", []models.TranscodeJobStatus{
		models.TranscodeJobStatusPending,
		models.TranscodeJobStatusRunning,
	}).Find(&jobs).Error
	return jobs, err
}
