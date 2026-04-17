package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type LocalStore struct {
	root string
}

func NewLocalStore(root string) (*LocalStore, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, fmt.Errorf("create media root: %w", err)
	}

	for _, dir := range []string{"raw", "hls", "thumbs"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			return nil, fmt.Errorf("create media subdir: %w", err)
		}
	}

	return &LocalStore{root: root}, nil
}

func (s *LocalStore) Root() string {
	return s.root
}

func (s *LocalStore) SaveRaw(videoID, ext string, src io.Reader) (string, error) {
	if ext == "" {
		ext = ".mp4"
	}

	rel := filepath.Join("raw", videoID, "source"+ext)
	abs := filepath.Join(s.root, rel)

	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return "", fmt.Errorf("create raw dir: %w", err)
	}

	f, err := os.Create(abs)
	if err != nil {
		return "", fmt.Errorf("create raw file: %w", err)
	}
	defer f.Close()

	if _, err = io.Copy(f, src); err != nil {
		return "", fmt.Errorf("write raw file: %w", err)
	}

	return rel, nil
}

func (s *LocalStore) HLSDir(videoID string) string {
	return filepath.Join(s.root, "hls", videoID)
}

func (s *LocalStore) HLSRelativeDir(videoID string) string {
	return filepath.Join("hls", videoID)
}

func (s *LocalStore) ThumbnailPath(videoID string) (abs string, rel string) {
	rel = filepath.Join("thumbs", videoID+".jpg")
	abs = filepath.Join(s.root, rel)
	return abs, rel
}

func (s *LocalStore) Absolute(rel string) string {
	return filepath.Join(s.root, rel)
}
