package main

import (
	"log"

	"github.com/bayupaths/portofolio-be/internal/app"
	"github.com/bayupaths/portofolio-be/internal/config"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if err := app.Run(cfg); err != nil {
		log.Fatalf("Application error: %v", err)
	}
}
