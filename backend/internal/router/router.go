package router

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"languo/backend/internal/config"
	"languo/backend/internal/handler"
	"languo/backend/internal/middleware"
	"languo/backend/internal/pkg/response"
)

func New(cfg *config.Config, logger *zap.Logger, handlers *handler.Handlers) *gin.Engine {
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()
	engine.Use(gin.Recovery())
	engine.Use(middleware.RequestLogger(logger))
	engine.Use(middleware.CORS())

	engine.GET("/health", func(c *gin.Context) {
		response.OK(c, gin.H{"status": "ok"})
	})

	engine.GET("/ready", func(c *gin.Context) {
		response.OK(c, gin.H{
			"status": "ready",
			"mode":   "mock",
		})
	})

	api := engine.Group("/api/v1")
	handlers.Register(api)

	return engine
}
