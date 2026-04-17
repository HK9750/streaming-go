package server

import (
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"streaming-go/internal/auth"
	"streaming-go/internal/handlers"
	"streaming-go/internal/middleware"
)

type Dependencies struct {
	AppEnv            string
	AllowedOrigins    []string
	MaxMultipartBytes int64
	TokenManager      *auth.TokenManager
	AuthHandler       *handlers.AuthHandler
	VideoHandler      *handlers.VideoHandler
	StreamHandler     *handlers.StreamHandler
}

func NewRouter(deps Dependencies) *gin.Engine {
	if deps.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(cors.New(cors.Config{
		AllowOrigins:     deps.AllowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	router.MaxMultipartMemory = deps.MaxMultipartBytes

	v1 := router.Group("/v1")
	{
		v1.GET("/healthz", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})

		authRoutes := v1.Group("/auth")
		{
			authRoutes.POST("/register", deps.AuthHandler.Register)
			authRoutes.POST("/login", deps.AuthHandler.Login)
		}

		protected := v1.Group("")
		protected.Use(middleware.AuthRequired(deps.TokenManager))
		{
			protected.GET("/auth/me", deps.AuthHandler.Me)
			protected.POST("/videos/upload", deps.VideoHandler.Upload)
			protected.GET("/videos", deps.VideoHandler.List)
			protected.GET("/videos/:id", deps.VideoHandler.Get)
			protected.GET("/videos/:id/status", deps.VideoHandler.Status)
		}

		stream := v1.Group("/stream")
		{
			stream.GET("/:id/:filename", deps.StreamHandler.File)
		}
	}

	return router
}
