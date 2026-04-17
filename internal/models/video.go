package models

import "time"

type VideoStatus string

const (
	VideoStatusUploaded   VideoStatus = "uploaded"
	VideoStatusQueued     VideoStatus = "queued"
	VideoStatusProcessing VideoStatus = "processing"
	VideoStatusReady      VideoStatus = "ready"
	VideoStatusFailed     VideoStatus = "failed"
)

type Video struct {
	ID            string      `gorm:"type:varchar(36);primaryKey" json:"id"`
	UserID        string      `gorm:"type:varchar(36);index;not null" json:"user_id"`
	Title         string      `gorm:"type:varchar(255);not null" json:"title"`
	Status        VideoStatus `gorm:"type:varchar(32);index;not null" json:"status"`
	SourcePath    string      `gorm:"type:text;not null" json:"source_path"`
	MasterPath    string      `gorm:"type:text" json:"master_path"`
	ThumbnailPath string      `gorm:"type:text" json:"thumbnail_path"`
	DurationSec   float64     `gorm:"type:double precision;default:0" json:"duration_sec"`
	ErrorMessage  string      `gorm:"type:text" json:"error_message"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`

	Renditions []VideoRendition `gorm:"foreignKey:VideoID" json:"renditions"`
}

type VideoRendition struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	VideoID      string    `gorm:"type:varchar(36);index;not null" json:"video_id"`
	Name         string    `gorm:"type:varchar(64);not null" json:"name"`
	Width        int       `gorm:"not null" json:"width"`
	Height       int       `gorm:"not null" json:"height"`
	Bandwidth    int       `gorm:"not null" json:"bandwidth"`
	Codec        string    `gorm:"type:varchar(64);not null" json:"codec"`
	PlaylistPath string    `gorm:"type:text;not null" json:"playlist_path"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
