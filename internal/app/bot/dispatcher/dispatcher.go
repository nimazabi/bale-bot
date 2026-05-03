package dispatcher

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/nimazabi/bale-bot/internal/app/bot/handler"
	"github.com/nimazabi/bale-bot/internal/app/bot/router"
)

type Dispatcher struct {
	bot     *tgbotapi.BotAPI
	router  *router.Router
	handler *handler.MessageHandler
}

func NewDispatcher(
	bot *tgbotapi.BotAPI,
	r *router.Router,
	h *handler.MessageHandler,
) *Dispatcher {
	return &Dispatcher{
		bot:     bot,
		router:  r,
		handler: h,
	}
}

func (d *Dispatcher) Start() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := d.bot.GetUpdatesChan(u)

	for update := range updates {

		// ✅ 1. Try command routing
		handled := d.router.Handle(update)
		if handled {
			continue
		}

		// ✅ 2. Fallback (non-command messages)
		d.handler.Handle(update)
	}
}
