package queue

import (
	"fmt"
	"time"

	"github.com/hibiken/asynq"
)

type Client struct {
	inner *asynq.Client
}

func NewClient(opt asynq.RedisClientOpt) *Client {
	return &Client{inner: asynq.NewClient(opt)}
}

func (c *Client) Close() error {
	return c.inner.Close()
}

func (c *Client) EnqueueTranscode(videoID string) error {
	task, err := NewTranscodeTask(TranscodePayload{VideoID: videoID})
	if err != nil {
		return err
	}

	_, err = c.inner.Enqueue(
		task,
		asynq.Queue(QueueDefault),
		asynq.MaxRetry(5),
		asynq.Timeout(45*time.Minute),
	)
	if err != nil {
		return fmt.Errorf("enqueue transcode task: %w", err)
	}

	return nil
}
