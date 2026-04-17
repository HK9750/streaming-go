package services

import (
	"context"
	"fmt"

	"streaming-go/internal/models"
	"streaming-go/internal/repo"
	"streaming-go/internal/storage"
	"streaming-go/internal/transcode"
)

type WorkerService struct {
	videos   *repo.VideoRepository
	store    *storage.LocalStore
	transcod *transcode.FFmpeg
}

func NewWorkerService(videos *repo.VideoRepository, store *storage.LocalStore, transcod *transcode.FFmpeg) *WorkerService {
	return &WorkerService{
		videos:   videos,
		store:    store,
		transcod: transcod,
	}
}

func (s *WorkerService) ProcessTranscode(ctx context.Context, videoID string) error {
	video, err := s.videos.FindByID(ctx, videoID)
	if err != nil {
		return fmt.Errorf("find video by id: %w", err)
	}
	if video == nil {
		return ErrVideoNotFound
	}

	if video.Status == models.VideoStatusReady {
		return nil
	}

	if err := s.videos.UpdateStatus(ctx, video.ID, models.VideoStatusProcessing, ""); err != nil {
		return fmt.Errorf("set processing status: %w", err)
	}

	inputPath := s.store.Absolute(video.SourcePath)
	hlsAbsDir := s.store.HLSDir(video.ID)
	hlsRelDir := s.store.HLSRelativeDir(video.ID)
	thumbAbs, thumbRel := s.store.ThumbnailPath(video.ID)

	output, err := s.transcod.TranscodeVOD(inputPath, hlsAbsDir, hlsRelDir, thumbAbs, thumbRel)
	if err != nil {
		_ = s.videos.UpdateStatus(ctx, video.ID, models.VideoStatusFailed, err.Error())
		return fmt.Errorf("transcode video: %w", err)
	}

	if err := s.videos.MarkReady(ctx, video.ID, output.MasterRelativePath, output.ThumbnailRelPath, output.Duration, output.Renditions); err != nil {
		_ = s.videos.UpdateStatus(ctx, video.ID, models.VideoStatusFailed, err.Error())
		return fmt.Errorf("mark ready: %w", err)
	}

	return nil
}
