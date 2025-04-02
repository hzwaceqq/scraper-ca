package bot

import (
	"kolsnipe/internal/listeners"
	"kolsnipe/internal/storage"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
)

type Bot struct {
	bot              *telego.Bot
	handler          *th.BotHandler
	sourceRepo       *storage.SourceRepository
	tokenRepo        *storage.TokenRepository
	telegramListener *listeners.TelegramListener
}

func NewBot(token string, sourceRepo *storage.SourceRepository, tokenRepo *storage.TokenRepository, telegramListener *listeners.TelegramListener) (*Bot, error) {
	tb, err := telego.NewBot(token)
	if err != nil {
		return nil, err
	}

	updates, err := tb.UpdatesViaLongPolling(nil)
	if err != nil {
		return nil, err
	}
	handler, err := th.NewBotHandler(tb, updates)
	if err != nil {
		return nil, err
	}

	return &Bot{
		bot:              tb,
		handler:          handler,
		sourceRepo:       sourceRepo,
		tokenRepo:        tokenRepo,
		telegramListener: telegramListener,
	}, nil
}

func (b *Bot) Start() {
	b.registerHandlers()
	b.registerCallbacks()
	go b.handler.Start()
}

func (b *Bot) SendNotification(chatID int64, text string) error {
	_, err := b.bot.SendMessage(tu.Message(
		tu.ID(chatID),
		text,
	).WithParseMode(telego.ModeHTML))
	return err
}
