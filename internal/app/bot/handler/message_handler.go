package handler

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/nimazabi/bale-bot/internal/app/bot/service"
	"github.com/nimazabi/bale-bot/internal/app/core/logger"
)

// MessageHandler will be simplified. It should not create its own router.
// Its main role will be to orchestrate specific command handlers.
type MessageHandler struct {
	bot *tgbotapi.BotAPI
	svc *service.BotService // BotService is needed for fallback/echo
	// We don't need a router here anymore. The global router is used.
}

// NewMessageHandler now only needs the bot API and potentially services.
// It should NOT create a router.
func NewMessageHandler(bot *tgbotapi.BotAPI, svc *service.BotService) *MessageHandler {
	return &MessageHandler{
		bot: bot,
		svc: svc,
		// router field removed
	}
}

// Handle is now responsible for the fallback logic (e.g., echo)
// Command routing is handled by the global Router instance passed to Dispatcher.
func (h *MessageHandler) Handle(update tgbotapi.Update) {

	// ✅ Safety check
	if update.Message == nil {
		logger.Info("Update is not a message, skipping.")
		return
	}

	text := update.Message.Text
	chatID := update.Message.Chat.ID

	logger.Info("Incoming message: " + text)

	// ✅ Ignore commands here
	// Commands are handled by Router
	if update.Message.IsCommand() {
		logger.Info("Command detected, router should handle it.")
		return
	}

	// ✅ Fallback behaviour (example: echo)
	err := h.svc.SendText(chatID, "Echo: "+text)
	if err != nil {
		logger.Error("Failed to send message")
	}
}
