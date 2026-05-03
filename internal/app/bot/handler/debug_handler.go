package handler

import (
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/nimazabi/bale-bot/internal/app/bot/router"
	"github.com/nimazabi/bale-bot/internal/app/bot/service"
	"github.com/nimazabi/bale-bot/internal/app/core/logger"
)

func DebugHandler(
	botService *service.BotService,
	payloadService *service.PayloadService,
) router.HandlerFunc {

	return func(update tgbotapi.Update) {

		chatID := update.Message.Chat.ID

		// ✅ 1. Check if Payload service exists
		if payloadService == nil {
			botService.SendText(chatID, "❌ PayloadService is not initialized.")
			return
		}

		// ✅ 2. Try calling CMS
		integrations, err := payloadService.GetIntegrations()
		if err != nil {
			botService.SendText(chatID,
				fmt.Sprintf("❌ PayloadCMS error: - %v", err),
			)
			return
		}

		msg := fmt.Sprintf(
			"✅ PayloadCMS Auth OK - 🧩 Found %d integrations.",
			len(integrations),
		)
		logger.Info(msg)
		// ✅ 3. Success
		botService.SendText(chatID, msg)
	}
}
