package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	App      AppConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Log      LogConfig
	CORS     CORSConfig
}

type AppConfig struct {
	Name string
	Env  string
	Port string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

type JWTConfig struct {
	Secret     string
	Expiration time.Duration
}

type LogConfig struct {
	Level    string
	Encoding string
}

type CORSConfig struct {
	AllowedOrigins []string
}

func LoadConfig() (*Config, error) {
	v := viper.New()

	v.SetConfigType("env")
	v.SetConfigName(".env")
	v.AddConfigPath(".")
	v.AddConfigPath("./")

	setDefaults(v)

	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file: %v", err)
		}
	}

	expiration, err := time.ParseDuration(v.GetString("JWT_EXPIRATION"))
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_EXPIRATION format: %v", err)
	}

	allowOrigins := strings.Split(v.GetString("CORS_ALLOWED_ORIGINS"), ",")
	for i, origin := range allowOrigins {
		allowOrigins[i] = strings.TrimSpace(origin)
	}

	config := &Config{
		App: AppConfig{
			Name: v.GetString("APP_NAME"),
			Env:  v.GetString("APP_ENV"),
			Port: v.GetString("APP_PORT"),
		},
		Database: DatabaseConfig{
			Host:     v.GetString("DB_HOST"),
			Port:     v.GetString("DB_PORT"),
			User:     v.GetString("DB_USER"),
			Password: v.GetString("DB_PASSWORD"),
			DBName:   v.GetString("DB_NAME"),
		},
		JWT: JWTConfig{
			Secret:     v.GetString("JWT_SECRET"),
			Expiration: expiration,
		},
		Log: LogConfig{
			Level:    v.GetString("LOG_LEVEL"),
			Encoding: v.GetString("LOG_ENCODING"),
		},
		CORS: CORSConfig{
			AllowedOrigins: allowOrigins,
		},
	}

	return config, nil
}

func setDefaults(v *viper.Viper) {
	// Server Configuration Defaults
	v.SetDefault("APP_NAME", "Portofolio Backend")
	v.SetDefault("APP_ENV", "development")
	v.SetDefault("APP_PORT", "8080")

	// Logging Configuration Defaults
	v.SetDefault("LOG_LEVEL", "debug")
	v.SetDefault("LOG_ENCODING", "console")

	// Database Configuration Defaults
	v.SetDefault("DB_HOST", "localhost")
	v.SetDefault("DB_PORT", "5432")
	v.SetDefault("DB_USER", "postgres")
	v.SetDefault("DB_PASSWORD", "")
	v.SetDefault("DB_NAME", "portofolio_db")

	// JWT Configuration Defaults
	v.SetDefault("JWT_SECRET", "change-this-secret-key")
	v.SetDefault("JWT_EXPIRATION", "24h")

	// CORS Configuration Defaults
	v.SetDefault("CORS_ALLOWED_ORIGINS", "*")
}
