package repositories

import (
	"gorm.io/gorm"
	"upload/models"
)

type VideoRepository interface {
	Create(video *models.Video) error
	GetByID(id string) (*models.Video, error)
	GetByUserID(userID string) ([]*models.Video, error)
	Update(video *models.Video) error
	Delete(id string) error
	GetWithTranscodeJob(id string) (*models.Video, error)
	GetPublicVideos() ([]*models.Video, error)
	GetAllPublicAndUserVideos(userID string) ([]*models.Video, error)
}

type videoRepository struct {
	db *gorm.DB
}

func NewVideoRepository(db *gorm.DB) VideoRepository {
	return &videoRepository{db: db}
}

func (r *videoRepository) Create(video *models.Video) error {
	return r.db.Create(video).Error
}

func (r *videoRepository) GetByID(id string) (*models.Video, error) {
	var video models.Video
	err := r.db.Where("id = ?", id).First(&video).Error
	if err != nil {
		return nil, err
	}
	return &video, nil
}

func (r *videoRepository) GetByUserID(userID string) ([]*models.Video, error) {
	var videos []*models.Video
	err := r.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&videos).Error
	return videos, err
}

func (r *videoRepository) Update(video *models.Video) error {
	return r.db.Save(video).Error
}

func (r *videoRepository) Delete(id string) error {
	return r.db.Delete(&models.Video{}, "id = ?", id).Error
}

func (r *videoRepository) GetWithTranscodeJob(id string) (*models.Video, error) {
	var video models.Video
	err := r.db.Preload("TranscodeJob").Where("id = ?", id).First(&video).Error
	if err != nil {
		return nil, err
	}
	return &video, nil
}

func (r *videoRepository) GetPublicVideos() ([]*models.Video, error) {
	var videos []*models.Video
	err := r.db.Where("is_public = ?", true).Order("created_at DESC").Find(&videos).Error
	return videos, err
}

func (r *videoRepository) GetAllPublicAndUserVideos(userID string) ([]*models.Video, error) {
	var videos []*models.Video
	err := r.db.Where("is_public = ? OR user_id = ?", true, userID).Order("created_at DESC").Find(&videos).Error
	return videos, err
}
