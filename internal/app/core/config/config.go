package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	BotToken        string
	APIEndpoint     string
	PayloadBaseURL  string
	PayloadApiToken string
}

func Load() *Config {
	// Load .env file automatically
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using system env")
	}

	return &Config{
		BotToken:        os.Getenv("BOT_TOKEN"),
		APIEndpoint:     os.Getenv("BOT_API_ENDPOINT"),
		PayloadBaseURL:  os.Getenv("PAYLOAD_BASE_URL"),
		PayloadApiToken: os.Getenv("PAYLOAD_API_TOKEN"),
	}
}
