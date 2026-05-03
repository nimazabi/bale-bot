package handler

import (
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/nimazabi/bale-bot/internal/app/bot/router"
	"github.com/nimazabi/bale-bot/internal/app/bot/service"
)

func safeStr(s *string) string {
	if s == nil {
		return "null"
	}
	return *s
}

func MediaHandler(
	botService *service.BotService,
	payloadService *service.PayloadService,
) router.HandlerFunc {

	return func(update tgbotapi.Update) {

		chatID := update.Message.Chat.ID

		// 1. Check
		if payloadService == nil {
			botService.SendText(chatID, "❌ PayloadService is not initialized.")
			return
		}

		// 2. Fetch data
		mediaItems, err := payloadService.FetchMedias()
		if err != nil {
			botService.SendText(chatID,
				fmt.Sprintf("❌ PayloadCMS error:\n%v", err),
			)
			return
		}

		if len(mediaItems) == 0 {
			botService.SendText(chatID, "⚠️ No media found in CMS.")
			return
		}

		// 3. Build readable text output
		out := fmt.Sprintf("📦 Found %d media items:\n\n", len(mediaItems))

		for _, m := range mediaItems {
			filename := safeStr(m.Filename)
			url := safeStr(m.URL)
			mime := safeStr(m.MimeType)

			out += fmt.Sprintf(
				"• %s\n  mime: %s\n  url: %s\n\n",
				filename,
				mime,
				url,
			)
		}

		botService.SendText(chatID, out)
	}
}
