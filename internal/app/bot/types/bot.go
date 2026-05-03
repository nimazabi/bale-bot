package types

import tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

type Bot interface {
	Send(tgbotapi.Chattable) (tgbotapi.Message, error)
}
