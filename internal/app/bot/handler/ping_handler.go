package handler

import (
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/nimazabi/bale-bot/internal/app/bot/router"
	"github.com/nimazabi/bale-bot/internal/app/bot/service"
)

func PingHandler(botSvc *service.BotService, payloadSvc *service.PayloadService) router.HandlerFunc {
	return func(update tgbotapi.Update) {
		chatID := update.Message.Chat.ID
		integrations, err := payloadSvc.GetIntegrations()
		if err != nil {
			botSvc.SendText(chatID, "Error fetching integrations.")
			return
		}
		botSvc.SendText(chatID,
			fmt.Sprintf("🧩 %d integrations found in Payload CMS.", len(integrations)))
	}
}
