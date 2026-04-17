package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/hibiken/asynq"

	"streaming-go/internal/app"
	"streaming-go/internal/queue"
)

func main() {
	container, err := app.Bootstrap()
	if err != nil {
		log.Fatalf("bootstrap application: %v", err)
	}
	defer container.QueueClient.Close()

	sqlDB, err := container.DB.DB()
	if err != nil {
		log.Fatalf("open sql db handle: %v", err)
	}
	defer sqlDB.Close()

	redisOpt := asynq.RedisClientOpt{
		Addr:     container.Config.RedisAddr,
		Password: container.Config.RedisPassword,
		DB:       container.Config.RedisDB,
	}

	srv := asynq.NewServer(redisOpt, asynq.Config{
		Concurrency: container.Config.WorkerConcurrency,
		Queues: map[string]int{
			queue.QueueDefault: 10,
		},
	})

	mux := asynq.NewServeMux()
	mux.HandleFunc(queue.TypeTranscodeVideo, container.WorkerHandler.ProcessTask)

	go func() {
		log.Printf("worker started with concurrency=%d", container.Config.WorkerConcurrency)
		if err := srv.Run(mux); err != nil {
			log.Fatalf("worker stopped with error: %v", err)
		}
	}()

	waitForShutdown(srv)
}

func waitForShutdown(srv *asynq.Server) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()
	log.Printf("shutdown signal received")
	srv.Shutdown()
}
