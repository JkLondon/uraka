package main

import (
	"log"

	"uraka/bot"
	"uraka/config"
	"uraka/database"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	db, err := database.NewDB(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	telegramBot, err := bot.NewBot(cfg, db)
	if err != nil {
		log.Fatalf("Failed to create bot: %v", err)
	}

	log.Println("Starting bot...")
	if err := telegramBot.Start(); err != nil {
		log.Fatalf("Bot error: %v", err)
	}
}
