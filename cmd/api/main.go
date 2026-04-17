package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"streaming-go/internal/app"
	"streaming-go/internal/server"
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

	router := server.NewRouter(server.Dependencies{
		AppEnv:            container.Config.AppEnv,
		AllowedOrigins:    container.Config.AllowedOrigins,
		MaxMultipartBytes: container.Config.MaxUploadMB * 1024 * 1024,
		TokenManager:      container.TokenManager,
		AuthHandler:       container.AuthHandler,
		VideoHandler:      container.VideoHandler,
		StreamHandler:     container.StreamHandler,
	})

	httpServer := &http.Server{
		Addr:              ":" + container.Config.HTTPPort,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("api listening on %s", httpServer.Addr)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http server failed: %v", err)
		}
	}()

	waitForShutdown(httpServer)
}

func waitForShutdown(httpServer *http.Server) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()
	log.Printf("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
		if closeErr := httpServer.Close(); closeErr != nil {
			log.Printf("force close failed: %v", closeErr)
		}
	}

	fmt.Println("api stopped")
}
