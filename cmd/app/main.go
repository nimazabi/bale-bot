package main

import (
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/nimazabi/bale-bot/internal/app/bot/botlogger"
	"github.com/nimazabi/bale-bot/internal/app/core/config"
	"github.com/nimazabi/bale-bot/internal/app/core/di"
)

func main() {
	cfg := config.Load()

	// Initialize pretty logging for tgbotapi
	botlogger.InitBotLogger()

	botAPI, err := tgbotapi.NewBotAPIWithAPIEndpoint(
		cfg.BotToken, // Ensure this matches your config struct field name
		cfg.APIEndpoint,
	)
	if err != nil {
		log.Panicf("❌ Failed to initialize bot: %v", err)
	}

	// 1. Enable Debug mode to see raw JSON requests/responses in console

	botAPI.Debug = true

	// 2. Print identity to confirm connection
	log.Printf("✅ Authorized on account: %s", botAPI.Self.UserName)

	container := di.NewContainer(cfg, botAPI)

	log.Println("🚀 Dispatcher starting...")

	// This blocks the main thread and waits for updates
	container.Dispatcher.Start()
}
