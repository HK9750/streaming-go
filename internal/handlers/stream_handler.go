package handlers

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"

	"streaming-go/internal/services"
	"streaming-go/internal/storage"
)

type StreamHandler struct {
	videos *services.VideoService
	store  *storage.LocalStore
}

func NewStreamHandler(videos *services.VideoService, store *storage.LocalStore) *StreamHandler {
	return &StreamHandler{videos: videos, store: store}
}

func (h *StreamHandler) Master(c *gin.Context) {
	video, err := h.videos.FindByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "video not found"})
		return
	}

	if strings.TrimSpace(video.MasterPath) == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "master playlist unavailable"})
		return
	}

	abs := h.store.Absolute(video.MasterPath)
	serveFile(c, abs, "application/vnd.apple.mpegurl")
}

func (h *StreamHandler) Thumbnail(c *gin.Context) {
	video, err := h.videos.FindByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "video not found"})
		return
	}

	if strings.TrimSpace(video.ThumbnailPath) == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "thumbnail unavailable"})
		return
	}

	abs := h.store.Absolute(video.ThumbnailPath)
	serveFile(c, abs, "image/jpeg")
}

func (h *StreamHandler) File(c *gin.Context) {
	video, err := h.videos.FindByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "video not found"})
		return
	}

	filename := strings.TrimSpace(c.Param("filename"))
	if filename == "" || filename == "." || filename == ".." || strings.Contains(filename, "/") || strings.Contains(filename, "\\") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid path"})
		return
	}

	if filename == "master.m3u8" {
		if strings.TrimSpace(video.MasterPath) == "" {
			c.JSON(http.StatusNotFound, gin.H{"error": "master playlist unavailable"})
			return
		}

		serveFile(c, h.store.Absolute(video.MasterPath), "application/vnd.apple.mpegurl")
		return
	}

	if filename == "thumbnail.jpg" {
		if strings.TrimSpace(video.ThumbnailPath) == "" {
			c.JSON(http.StatusNotFound, gin.H{"error": "thumbnail unavailable"})
			return
		}

		serveFile(c, h.store.Absolute(video.ThumbnailPath), "image/jpeg")
		return
	}

	root := h.store.HLSDir(video.ID)
	abs := filepath.Join(root, filename)

	ext := strings.ToLower(filepath.Ext(abs))
	contentType := "application/octet-stream"
	if ext == ".m3u8" {
		contentType = "application/vnd.apple.mpegurl"
	}
	if ext == ".ts" {
		contentType = "video/mp2t"
	}

	serveFile(c, abs, contentType)
}

func serveFile(c *gin.Context, path, contentType string) {
	if _, err := os.Stat(path); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
		return
	}

	c.Header("Cache-Control", "public, max-age=60")
	c.Header("Content-Type", contentType)
	c.File(path)
}
