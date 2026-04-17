package worker

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"

	"streaming-go/internal/queue"
	"streaming-go/internal/services"
)

type Handler struct {
	service *services.WorkerService
}

func NewHandler(service *services.WorkerService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ProcessTask(ctx context.Context, task *asynq.Task) error {
	if task.Type() != queue.TypeTranscodeVideo {
		return fmt.Errorf("unsupported task type: %s", task.Type())
	}

	var payload queue.TranscodePayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("decode task payload: %w", err)
	}

	if payload.VideoID == "" {
		return fmt.Errorf("missing video_id in payload")
	}

	return h.service.ProcessTranscode(ctx, payload.VideoID)
}
