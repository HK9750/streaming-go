package services

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	"streaming-go/internal/models"
	"streaming-go/internal/queue"
	"streaming-go/internal/repo"
	"streaming-go/internal/storage"
)

var (
	ErrVideoNotFound      = errors.New("video not found")
	ErrUnsupportedVideo   = errors.New("unsupported video format")
	allowedVideoExtension = map[string]struct{}{
		".mp4":  {},
		".mov":  {},
		".mkv":  {},
		".webm": {},
		".avi":  {},
	}
)

type UploadInput struct {
	UserID   string
	Title    string
	Filename string
	Source   io.Reader
}

type VideoService struct {
	videos *repo.VideoRepository
	store  *storage.LocalStore
	queue  *queue.Client
}

func NewVideoService(videos *repo.VideoRepository, store *storage.LocalStore, queueClient *queue.Client) *VideoService {
	return &VideoService{
		videos: videos,
		store:  store,
		queue:  queueClient,
	}
}

func (s *VideoService) Upload(ctx context.Context, input UploadInput) (*models.Video, error) {
	videoID := uuid.NewString()

	title := strings.TrimSpace(input.Title)
	if title == "" {
		title = strings.TrimSuffix(filepath.Base(input.Filename), filepath.Ext(input.Filename))
	}
	if title == "" {
		title = "Untitled"
	}

	ext := strings.ToLower(strings.TrimSpace(filepath.Ext(input.Filename)))
	if ext == "" {
		ext = ".mp4"
	}
	if _, ok := allowedVideoExtension[ext]; !ok {
		return nil, ErrUnsupportedVideo
	}

	relRaw, err := s.store.SaveRaw(videoID, ext, input.Source)
	if err != nil {
		return nil, fmt.Errorf("save raw upload: %w", err)
	}

	video := &models.Video{
		ID:         videoID,
		UserID:     input.UserID,
		Title:      title,
		Status:     models.VideoStatusUploaded,
		SourcePath: filepath.ToSlash(relRaw),
	}

	if err := s.videos.Create(ctx, video); err != nil {
		return nil, fmt.Errorf("create video record: %w", err)
	}

	if err := s.videos.UpdateStatus(ctx, video.ID, models.VideoStatusQueued, ""); err != nil {
		return nil, fmt.Errorf("update video queued status: %w", err)
	}
	video.Status = models.VideoStatusQueued

	if err := s.queue.EnqueueTranscode(video.ID); err != nil {
		_ = s.videos.UpdateStatus(ctx, video.ID, models.VideoStatusFailed, err.Error())
		return nil, fmt.Errorf("enqueue transcode: %w", err)
	}

	return video, nil
}

func (s *VideoService) List(ctx context.Context, userID string, limit int) ([]models.Video, error) {
	return s.videos.ListByUserID(ctx, userID, limit)
}

func (s *VideoService) Get(ctx context.Context, userID, videoID string) (*models.Video, error) {
	video, err := s.videos.FindByIDAndUserID(ctx, videoID, userID)
	if err != nil {
		return nil, err
	}
	if video == nil {
		return nil, ErrVideoNotFound
	}

	return video, nil
}

func (s *VideoService) FindByID(ctx context.Context, videoID string) (*models.Video, error) {
	video, err := s.videos.FindByID(ctx, videoID)
	if err != nil {
		return nil, err
	}
	if video == nil {
		return nil, ErrVideoNotFound
	}

	return video, nil
}
