package listeners

import (
	"context"
	"kolsnipe/internal/config"
	"kolsnipe/internal/storage"

	"github.com/amarnathcjd/gogram/telegram"
)

type TelegramListener struct {
	Client     *telegram.Client
	sourceRepo SourceRepo
	tokenRepo  TokenRepo
	channelMgr *ChannelManager
	notifier   Notifier
	config     *config.Config
}

type SourceRepo interface {
	GetSources(ctx context.Context) ([]storage.Source, error)
	GetByID(ctx context.Context, id string) (*storage.Source, error)
}

type TokenRepo interface {
	AddToken(ctx context.Context, token, blockchain, sourceID string, messageTS int64) (bool, error)
	IsTokenExists(ctx context.Context, token, blockchain, sourceID string) (bool, error)
}

type Notifier interface {
	SendNotification(chatID int64, text string) error
}

func NewTelegramListener(client *telegram.Client, sourceRepo *storage.SourceRepository, tokenRepo *storage.TokenRepository) *TelegramListener {
	return &TelegramListener{
		Client:     client,
		sourceRepo: sourceRepo,
		tokenRepo:  tokenRepo,
		channelMgr: NewChannelManager(sourceRepo),
	}
}

func (l *TelegramListener) Initialize() error {
	if err := l.channelMgr.LoadAll(); err != nil {
		return err
	}

	l.Client.On("message", l.messageHandler)
	return nil
}

func (l *TelegramListener) SetNotifier(notifier Notifier) {
	l.notifier = notifier
}

func (l *TelegramListener) SetConfig(cfg *config.Config) {
	l.config = cfg
}

func (l *TelegramListener) AddChannel(sourceID string) {
	l.channelMgr.Add(sourceID)
}

func (l *TelegramListener) RemoveChannel(sourceID int64) {
	l.channelMgr.Remove(sourceID)
}
