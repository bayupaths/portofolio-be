package router

import (
	"time"

	"github.com/bayupaths/portofolio-be/internal/config"
	"github.com/bayupaths/portofolio-be/pkg/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func SetupRouter(cfg *config.Config) *gin.Engine {
	r := gin.New()

	r.Use(ginZapLogger(), gin.Recovery())

	v1 := r.Group("/api/v1")
	{
		v1.GET("ping", pingHandler)
		v1.GET("health", healthHandler)
	}

	return r
}

func pingHandler(c *gin.Context) {
	logger.Debug("Ping request received",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("remote_addr", c.ClientIP()),
		zap.String("user_agent", c.Request.UserAgent()),
	)

	c.JSON(200, gin.H{
		"message": "pong",
		"timestamp": gin.H{
			"unix":    time.Now().Unix(),
			"rfc3339": time.Now().Format(time.RFC3339),
		},
	})
}

func healthHandler(c *gin.Context) {
	c.JSON(200, gin.H{
		"status": "healthy",
		"timestamp": gin.H{
			"unix":    time.Now().Unix(),
			"rfc3339": time.Now().Format(time.RFC3339),
		},
	})
}

// Middleware untuk integrasi Gin dengan Zap logger
func ginZapLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Process request
		c.Next()

		latency := time.Since(start)

		// Log request details
		logger.Info("HTTP Request",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", c.Writer.Status()),
			zap.String("remote_addr", c.ClientIP()),
			zap.String("user_agent", c.Request.UserAgent()),
			zap.Duration("latency", latency),
		)
	}
}
