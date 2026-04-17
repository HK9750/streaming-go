package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"streaming-go/internal/middleware"
	"streaming-go/internal/models"
	"streaming-go/internal/services"
)

type VideoHandler struct {
	service *services.VideoService
}

func NewVideoHandler(service *services.VideoService) *VideoHandler {
	return &VideoHandler{service: service}
}

func (h *VideoHandler) Upload(c *gin.Context) {
	userID, ok := middleware.CurrentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	file, err := c.FormFile("video")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "video file is required"})
		return
	}

	opened, err := file.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unable to read uploaded file"})
		return
	}
	defer opened.Close()

	title := c.PostForm("title")

	video, err := h.service.Upload(c.Request.Context(), services.UploadInput{
		UserID:   userID,
		Title:    title,
		Filename: file.Filename,
		Source:   opened,
	})
	if err != nil {
		if errors.Is(err, services.ErrUnsupportedVideo) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported video format"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to process upload"})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{"video": toVideoResponse(video)})
}

func (h *VideoHandler) List(c *gin.Context) {
	userID, ok := middleware.CurrentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "25"))
	videos, err := h.service.List(c.Request.Context(), userID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list videos"})
		return
	}

	data := make([]gin.H, 0, len(videos))
	for i := range videos {
		data = append(data, toVideoResponse(&videos[i]))
	}

	c.JSON(http.StatusOK, gin.H{"videos": data})
}

func (h *VideoHandler) Get(c *gin.Context) {
	userID, ok := middleware.CurrentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	video, err := h.service.Get(c.Request.Context(), userID, c.Param("id"))
	if err != nil {
		if errors.Is(err, services.ErrVideoNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "video not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch video"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"video": toVideoResponse(video)})
}

func (h *VideoHandler) Status(c *gin.Context) {
	h.Get(c)
}

func toVideoResponse(video *models.Video) gin.H {
	renditions := make([]gin.H, 0, len(video.Renditions))
	for _, item := range video.Renditions {
		renditions = append(renditions, gin.H{
			"name":          item.Name,
			"width":         item.Width,
			"height":        item.Height,
			"bandwidth":     item.Bandwidth,
			"codec":         item.Codec,
			"playlist_path": item.PlaylistPath,
		})
	}

	masterURL := ""
	thumbnailURL := ""
	if video.MasterPath != "" {
		masterURL = "/v1/stream/" + video.ID + "/master.m3u8"
	}
	if video.ThumbnailPath != "" {
		thumbnailURL = "/v1/stream/" + video.ID + "/thumbnail.jpg"
	}

	return gin.H{
		"id":             video.ID,
		"title":          video.Title,
		"status":         video.Status,
		"source_path":    video.SourcePath,
		"master_path":    video.MasterPath,
		"thumbnail_path": video.ThumbnailPath,
		"duration_sec":   video.DurationSec,
		"error_message":  video.ErrorMessage,
		"renditions":     renditions,
		"master_url":     masterURL,
		"thumbnail_url":  thumbnailURL,
		"created_at":     video.CreatedAt,
		"updated_at":     video.UpdatedAt,
	}
}
