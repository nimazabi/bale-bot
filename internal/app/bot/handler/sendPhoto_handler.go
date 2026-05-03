package handler

import (
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/nimazabi/bale-bot/internal/app/bot/router"
	"github.com/nimazabi/bale-bot/internal/app/bot/service"
)

func TestHandler(botSvc *service.BotService) router.HandlerFunc {
	return func(update tgbotapi.Update) {
		chatID := update.Message.Chat.ID
		err := botSvc.SendPhoto(
			chatID,
			tgbotapi.FilePath("assets/01.jpg"),
			"Hello",
		)
		if err != nil {
			log.Printf("❌ Failed to send photo: %v", err)
			botSvc.SendText(chatID, "Oops! I couldn't find the image file on the server.")
			return
		}
	}

}
