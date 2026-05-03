package routes

import (
	"github.com/nimazabi/bale-bot/internal/app/bot/handler"
	"github.com/nimazabi/bale-bot/internal/app/bot/router"
	"github.com/nimazabi/bale-bot/internal/app/bot/service"
)

func RegisterBotRoutes(
	r *router.Router,
	botSvc *service.BotService,
	payloadSvc *service.PayloadService) {

	// Command Handlers
	r.Register("/debug", handler.DebugHandler(botSvc, payloadSvc))
	r.Register("/media", handler.MediaHandler(botSvc, payloadSvc))

	r.Register("/start", handler.StartHandler(botSvc))
	r.Register("/test", handler.MenuHandler(botSvc))
	r.Register("/ping", handler.PingHandler(botSvc, payloadSvc))
	// Future:
	// r.Register("/help", handler.HelpHandler(botSvc))
	// r.Register("/ping", handler.PingHandler(botSvc))
}
