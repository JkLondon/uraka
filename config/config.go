package config

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

// Config holds application configuration
type Config struct {
	TelegramToken string
	DatabasePath  string
	TimeZone      *time.Location
	DemoMode      bool
}

// LoadConfig loads configuration from environment variables and .env file
func LoadConfig() (*Config, error) {
	// Try to load .env file (ignore error if file doesn't exist)
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found, using environment variables only")
	}

	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		return nil, ErrMissingToken
	}

	dbPath := os.Getenv("DATABASE_PATH")
	if dbPath == "" {
		dbPath = "uraka.db"
	}

	demoMode := os.Getenv("DEMO_MODE") == "true"

	// Madrid timezone
	madridTZ, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		return nil, err
	}

	return &Config{
		TelegramToken: token,
		DatabasePath:  dbPath,
		TimeZone:      madridTZ,
		DemoMode:      demoMode,
	}, nil
}
