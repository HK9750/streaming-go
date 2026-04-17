package queue

import (
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"
)

const (
	TypeTranscodeVideo = "video:transcode"
	QueueDefault       = "default"
)

type TranscodePayload struct {
	VideoID string `json:"video_id"`
}

func NewTranscodeTask(payload TranscodePayload) (*asynq.Task, error) {
	b, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal transcode payload: %w", err)
	}

	return asynq.NewTask(TypeTranscodeVideo, b), nil
}
