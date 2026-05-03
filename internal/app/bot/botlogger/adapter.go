package botlogger

import (
	"fmt"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/nimazabi/bale-bot/internal/app/core/logger"
)

// This implements tgbotapi's logger interface (Printf / Println).
type BotPrettyLogger struct{}

func (BotPrettyLogger) Println(v ...interface{}) {
	logger.Debug(formatBotLog(v...))
}

func (BotPrettyLogger) Printf(format string, v ...interface{}) {
	logger.Debug(formatBotLog(v...))
}

func formatBotLog(v ...interface{}) string {
	msg := fmt.Sprint(v...)

	// find JSON start
	idx := strings.Index(msg, "{")
	if idx == -1 {
		return msg
	}

	prefix := msg[:idx]
	jsonPart := msg[idx:]

	return prefix + "\n" + logger.PrettyJSON(jsonPart)
}

func InitBotLogger() {
	tgbotapi.SetLogger(BotPrettyLogger{})
}
