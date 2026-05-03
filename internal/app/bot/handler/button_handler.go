package handler

import (
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/nimazabi/bale-bot/internal/app/bot/router"
	"github.com/nimazabi/bale-bot/internal/app/bot/service"
)

func MenuHandler(botSvc *service.BotService) router.HandlerFunc {
	return func(update tgbotapi.Update) {
		chatID := update.Message.Chat.ID

		buttons := [][]string{
			{"🎬 Start", "ℹ️ Help"},
			{"⚙️ Settings", "❌ Exit"},
		}

		err := botSvc.SendKeyboard(chatID, "Choose an option:", buttons)
		if err != nil {
			log.Printf("❌ Failed to send keyboard: %v", err)
		}
	}
}
