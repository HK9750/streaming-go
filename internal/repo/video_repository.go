package repo

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"streaming-go/internal/models"
)

type VideoRepository struct {
	db *gorm.DB
}

func NewVideoRepository(db *gorm.DB) *VideoRepository {
	return &VideoRepository{db: db}
}

func (r *VideoRepository) Create(ctx context.Context, video *models.Video) error {
	return r.db.WithContext(ctx).Create(video).Error
}

func (r *VideoRepository) FindByID(ctx context.Context, id string) (*models.Video, error) {
	var video models.Video
	err := r.db.WithContext(ctx).
		Preload("Renditions").
		First(&video, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &video, nil
}

func (r *VideoRepository) FindByIDAndUserID(ctx context.Context, videoID, userID string) (*models.Video, error) {
	var video models.Video
	err := r.db.WithContext(ctx).
		Preload("Renditions").
		First(&video, "id = ? AND user_id = ?", videoID, userID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &video, nil
}

func (r *VideoRepository) ListByUserID(ctx context.Context, userID string, limit int) ([]models.Video, error) {
	if limit <= 0 {
		limit = 25
	}

	videos := make([]models.Video, 0, limit)
	err := r.db.WithContext(ctx).
		Preload("Renditions").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&videos).Error
	if err != nil {
		return nil, err
	}

	return videos, nil
}

func (r *VideoRepository) UpdateStatus(ctx context.Context, videoID string, status models.VideoStatus, errMsg string) error {
	updates := map[string]any{
		"status":        status,
		"error_message": errMsg,
	}

	return r.db.WithContext(ctx).
		Model(&models.Video{}).
		Where("id = ?", videoID).
		Updates(updates).Error
}

func (r *VideoRepository) MarkReady(ctx context.Context, videoID, masterPath, thumbnailPath string, duration float64, renditions []models.VideoRendition) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("video_id = ?", videoID).Delete(&models.VideoRendition{}).Error; err != nil {
			return err
		}

		for idx := range renditions {
			renditions[idx].VideoID = videoID
		}

		if len(renditions) > 0 {
			if err := tx.Create(&renditions).Error; err != nil {
				return err
			}
		}

		return tx.Model(&models.Video{}).
			Where("id = ?", videoID).
			Updates(map[string]any{
				"status":         models.VideoStatusReady,
				"master_path":    masterPath,
				"thumbnail_path": thumbnailPath,
				"duration_sec":   duration,
				"error_message":  "",
			}).Error
	})
}
