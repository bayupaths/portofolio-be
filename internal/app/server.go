package app

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bayupaths/portofolio-be/internal/config"
	"github.com/bayupaths/portofolio-be/internal/infrastructure/database"
	"github.com/bayupaths/portofolio-be/internal/infrastructure/router"
	"github.com/bayupaths/portofolio-be/pkg/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func Run(cfg *config.Config) error {
	if err := logger.InitLogger(cfg.Log.Level, cfg.Log.Encoding, cfg.App.Env); err != nil {
		return err
	}
	defer logger.Sync()

	logger.Info("Starting application...",
		zap.String("name", cfg.App.Name),
		zap.String("env", cfg.App.Env),
		zap.String("port", cfg.App.Port),
	)

	if err := database.InitDB(cfg); err != nil {
		logger.Fatal("Failed to initialize database", zap.Error(err))
	}

	defer func() {
		if err := database.CloseDB(); err != nil {
			log.Printf("failed to close database: %v", err)
		}
	}()

	switch cfg.App.Env {
	case "production":
		gin.SetMode(gin.ReleaseMode)
	case "test":
		gin.SetMode(gin.TestMode)
	default:
		gin.SetMode(gin.DebugMode)
	}

	r := router.SetupRouter(cfg)

	srv := &http.Server{
		Addr:    ":" + cfg.App.Port,
		Handler: r,
	}

	go func() {
		logger.Info("Server started",
			zap.String("port", cfg.App.Port),
			zap.Strings("cors_origins", cfg.CORS.AllowedOrigins),
		)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Server stopped unexpectedly", zap.Error(err))
		}
	}()

	gracefulShutdown(srv)
	logger.Info("Server exited properly")

	return nil
}

func gracefulShutdown(srv *http.Server) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Forced shutdown due to timeout", zap.Error(err))
	}
}
