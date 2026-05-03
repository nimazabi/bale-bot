package router

import (
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// HandlerFunc defines the signature for update handlers.
// It now accepts the full update.
type HandlerFunc func(update tgbotapi.Update)
type Router struct {
	routes map[string]HandlerFunc
}

func NewRouter() *Router {
	return &Router{
		routes: make(map[string]HandlerFunc),
	}
}
func (r *Router) Register(command string, handler HandlerFunc) {
	r.routes[command] = handler
}

// / Handle processes an update.
// Returns true if a command was matched and handled, false otherwise.
func (r *Router) Handle(update tgbotapi.Update) bool {
	// We are primarily concerned with message updates for now.
	if update.Message == nil {
		return false // Not a message update, skip.
	}

	text := update.Message.Text

	// Basic command check
	if !strings.HasPrefix(text, "/") {
		return false // Not a command.
	}
	// Extract the command (first word)
	cmd := strings.Split(text, " ")[0]
	// Find and execute the handler if it exists
	if handler, ok := r.routes[cmd]; ok {
		handler(update) // Pass the whole update to the registered handler
		return true
	}
	return false // No handler found for this command.
}
