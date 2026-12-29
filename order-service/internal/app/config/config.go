package config

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"

	"github.com/GetLivreru/order-service/internal/app/config/section"
)

type Config struct {
	Repository section.Repository
	Processor  section.Processor
	Monitor    section.Monitor
}

var Root Config

// Load reads the optional .env file and fills Root from APP_* variables.
func Load() {
	if err := godotenv.Load(); err != nil {
		log.Printf("No .env file loaded: %v", err)
	}
	if err := envconfig.Process("APP", &Root); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
}
