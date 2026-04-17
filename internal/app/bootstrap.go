package app

import (
	"context"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"gorm.io/gorm"

	"streaming-go/internal/auth"
	"streaming-go/internal/config"
	"streaming-go/internal/db"
	"streaming-go/internal/handlers"
	"streaming-go/internal/models"
	"streaming-go/internal/queue"
	"streaming-go/internal/repo"
	"streaming-go/internal/services"
	"streaming-go/internal/storage"
	"streaming-go/internal/transcode"
	"streaming-go/internal/worker"
)

const migrationAdvisoryLockID int64 = 4021001

type Container struct {
	Config        config.Config
	DB            *gorm.DB
	TokenManager  *auth.TokenManager
	Store         *storage.LocalStore
	QueueClient   *queue.Client
	UserRepo      *repo.UserRepository
	VideoRepo     *repo.VideoRepository
	AuthService   *services.AuthService
	VideoService  *services.VideoService
	WorkerService *services.WorkerService
	AuthHandler   *handlers.AuthHandler
	VideoHandler  *handlers.VideoHandler
	StreamHandler *handlers.StreamHandler
	WorkerHandler *worker.Handler
}

func Bootstrap() (*Container, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	database, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}

	if err := runMigrations(database); err != nil {
		return nil, fmt.Errorf("auto migrate models: %w", err)
	}

	store, err := storage.NewLocalStore(cfg.MediaRoot)
	if err != nil {
		return nil, fmt.Errorf("init storage: %w", err)
	}

	redisOpt := asynq.RedisClientOpt{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	}

	queueClient := queue.NewClient(redisOpt)
	tokenManager := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTIssuer, cfg.AccessTokenTTL)

	userRepo := repo.NewUserRepository(database)
	videoRepo := repo.NewVideoRepository(database)

	authService := services.NewAuthService(userRepo, tokenManager)
	videoService := services.NewVideoService(videoRepo, store, queueClient)
	workerService := services.NewWorkerService(videoRepo, store, transcode.New(cfg.FFmpegBin, cfg.FFprobeBin))

	authHandler := handlers.NewAuthHandler(authService)
	videoHandler := handlers.NewVideoHandler(videoService)
	streamHandler := handlers.NewStreamHandler(videoService, store)
	workerHandler := worker.NewHandler(workerService)

	return &Container{
		Config:        cfg,
		DB:            database,
		TokenManager:  tokenManager,
		Store:         store,
		QueueClient:   queueClient,
		UserRepo:      userRepo,
		VideoRepo:     videoRepo,
		AuthService:   authService,
		VideoService:  videoService,
		WorkerService: workerService,
		AuthHandler:   authHandler,
		VideoHandler:  videoHandler,
		StreamHandler: streamHandler,
		WorkerHandler: workerHandler,
	}, nil
}

func runMigrations(database *gorm.DB) error {
	sqlDB, err := database.DB()
	if err != nil {
		return fmt.Errorf("get sql db handle: %w", err)
	}

	lockCtx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	conn, err := sqlDB.Conn(lockCtx)
	if err != nil {
		return fmt.Errorf("open db connection for migration lock: %w", err)
	}
	defer conn.Close()

	if _, err := conn.ExecContext(lockCtx, "SELECT pg_advisory_lock($1)", migrationAdvisoryLockID); err != nil {
		return fmt.Errorf("acquire migration lock: %w", err)
	}
	defer func() {
		unlockCtx, unlockCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer unlockCancel()
		_, _ = conn.ExecContext(unlockCtx, "SELECT pg_advisory_unlock($1)", migrationAdvisoryLockID)
	}()

	if err := database.AutoMigrate(&models.User{}, &models.Video{}, &models.VideoRendition{}); err != nil {
		return err
	}

	return nil
}
