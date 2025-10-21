package logger

import (
	"fmt"
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var Logger *zap.Logger

func InitLogger(level string, encoding string, env string) error {
	var cfg zap.Config

	if env == "production" {
		cfg = zap.NewProductionConfig()
		// In production, write to file
		cfg.OutputPaths = []string{
			"stdout",       // Console
			"logs/app.log", // File
		}
		cfg.ErrorOutputPaths = []string{
			"stderr",
			"logs/error.log",
		}
	} else {
		cfg = zap.NewDevelopmentConfig()
		// In development, also write to file (optional)
		cfg.OutputPaths = []string{
			"stdout",
			"logs/app.log",
		}
		cfg.ErrorOutputPaths = []string{
			"stderr",
			"logs/error.log",
		}
	}

	// Ensure logs directory exists
	if err := os.MkdirAll("logs", 0755); err != nil {
		return fmt.Errorf("failed to create logs directory: %v", err)
	}

	cfg.Encoding = encoding

	// Set log level
	logLevel, err := zapcore.ParseLevel(level)
	if err != nil {
		return fmt.Errorf("invalid log level: %v", err)
	}

	cfg.Level = zap.NewAtomicLevelAt(logLevel)
	cfg.EncoderConfig.TimeKey = "timestamp"
	cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	cfg.EncoderConfig.StacktraceKey = "" // Disable stacktrace

	logger, err := cfg.Build(
		zap.AddCaller(),
		zap.AddCallerSkip(1), // Skip 1 level karena kita pakai wrapper functions
	)

	if err != nil {
		return fmt.Errorf("failed to initialize logger: %v", err)
	}

	Logger = logger
	return nil
}

func Sync() {
	if Logger != nil {
		_ = Logger.Sync()
	}
}

// Info logs a message at InfoLevel
func Info(msg string, fields ...zap.Field) {
	Logger.Info(msg, fields...)
}

// Debug logs a message at DebugLevel
func Debug(msg string, fields ...zap.Field) {
	Logger.Debug(msg, fields...)
}

// Warn logs a message at WarnLevel
func Warn(msg string, fields ...zap.Field) {
	Logger.Warn(msg, fields...)
}

// Error logs a message at ErrorLevel
func Error(msg string, fields ...zap.Field) {
	Logger.Error(msg, fields...)
}

// Fatal logs a message at FatalLevel and then calls os.Exit(1)
func Fatal(msg string, fields ...zap.Field) {
	Logger.Fatal(msg, fields...)
}

// Panic logs a message at PanicLevel and then panics
func Panic(msg string, fields ...zap.Field) {
	Logger.Panic(msg, fields...)
}

// With creates a child logger and adds structured context to it
func With(fields ...zap.Field) *zap.Logger {
	return Logger.With(fields...)
}

// Sugar returns a sugared logger for easier use with string formatting
func Sugar() *zap.SugaredLogger {
	return Logger.Sugar()
}
