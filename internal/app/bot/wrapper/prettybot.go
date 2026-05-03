package wrapper

import (
	"encoding/json"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/nimazabi/bale-bot/internal/app/core/logger"
)

type PrettyBot struct {
	*tgbotapi.BotAPI
}

func New(bot *tgbotapi.BotAPI) *PrettyBot {
	return &PrettyBot{bot}
}

func (pb *PrettyBot) Send(c tgbotapi.Chattable) (tgbotapi.Message, error) {
	// Call the real Telegram/Bale API
	msg, err := pb.BotAPI.Send(c)

	// Log pretty JSON of the message we received back
	raw, _ := json.Marshal(msg)
	logger.Debug("📨 Bale API Response:\n" + logger.PrettyJSON(string(raw)))

	return msg, err
}
