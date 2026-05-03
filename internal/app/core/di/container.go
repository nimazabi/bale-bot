package di

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/nimazabi/bale-bot/internal/app/bot/dispatcher"
	"github.com/nimazabi/bale-bot/internal/app/bot/handler"
	"github.com/nimazabi/bale-bot/internal/app/bot/router"
	"github.com/nimazabi/bale-bot/internal/app/bot/routes"
	"github.com/nimazabi/bale-bot/internal/app/bot/service"

	"github.com/nimazabi/bale-bot/internal/app/core/config"

	"github.com/nimazabi/bale-bot/internal/app/integrations/httpclient"
	"github.com/nimazabi/bale-bot/internal/app/integrations/payloadcms"
)

type Container struct {
	Cfg *config.Config
	Bot *tgbotapi.BotAPI

	BotService *service.BotService

	Router     *router.Router
	Dispatcher *dispatcher.Dispatcher

	PayloadClient  *payloadcms.Client
	PayloadService *service.PayloadService
}

func NewContainer(cfg *config.Config, bot *tgbotapi.BotAPI) *Container {

	c := &Container{
		Cfg: cfg,
		Bot: bot,
		// Bot: wrapper.New(bot),
	}

	// Core bot service
	// c.BotService = service.NewBotService(bot)
	c.BotService = service.NewBotService(c.Bot)

	// Optional Payload integration
	if cfg.PayloadBaseURL != "" {
		baseHTTP := httpclient.NewClient(cfg.PayloadBaseURL, cfg.PayloadApiToken)
		c.PayloadClient = payloadcms.NewClient(baseHTTP)
		c.PayloadService = service.NewPayloadService(c.PayloadClient)
	}

	// Router
	c.Router = router.NewRouter()

	// ✅ REGISTER ROUTES HERE
	routes.RegisterBotRoutes(
		c.Router,
		c.BotService,
		c.PayloadService,
	)

	// Dispatcher
	c.Dispatcher = dispatcher.NewDispatcher(
		bot,
		c.Router,
		handler.NewMessageHandler(bot, c.BotService),
	)

	return c
}
