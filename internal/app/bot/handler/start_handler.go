package handler

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/nimazabi/bale-bot/internal/app/bot/router"
	"github.com/nimazabi/bale-bot/internal/app/bot/service"
)

func StartHandler(botSvc *service.BotService) router.HandlerFunc {
	return func(update tgbotapi.Update) {
		botSvc.SendText(update.Message.Chat.ID, "Hello Nima 🚀")
	}

}
