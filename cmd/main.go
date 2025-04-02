package main

import (
	"context"
	"kolsnipe/internal/bot"
	"kolsnipe/internal/config"
	"kolsnipe/internal/listeners"
	"kolsnipe/internal/storage"
	"log"
	"os"
	"os/signal"

	"kolsnipe/internal/logger"

	"github.com/amarnathcjd/gogram/telegram"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	logger.Init(cfg.Debug)
	logger.Infof("starting application")

	if err := os.MkdirAll("data", 0755); err != nil {
		log.Fatalf("failed to create data dir: %v", err)
	}

	db, err := storage.InitDB("./data/" + cfg.Database.Path)
	if err != nil {
		log.Fatal("database initialization failed", "error", err)
	}
	sourceRepo := storage.NewSourceRepository(db)
	tokenRepo := storage.NewTokenRepository(db)

	userClient, err := telegram.NewClient(telegram.ClientConfig{
		AppID:    int32(cfg.Telegram.ApiID),
		AppHash:  cfg.Telegram.ApiHash,
		Session:  "data/user.session",
		Cache:    telegram.NewCache("data/cache.db"),
		LogLevel: telegram.LogDisable,
	})
	if err != nil {
		log.Fatalf("failed create new user client: %v", err)
	}
	userClient.Conn()
	if err := userClient.AuthPrompt(); err != nil {
		log.Fatal("user authentication failed", "error", err)
	}
	listener := listeners.NewTelegramListener(userClient, sourceRepo, tokenRepo)
	listener.SetConfig(cfg)
	if err := listener.Initialize(); err != nil {
		log.Fatal("listener initialization failed", "error", err)
	}

	if err := userClient.Connect(); err != nil {
		log.Fatalf("failed start monitoring: %v", err)
	}
	logger.Infof("telegram monitoring started")

	telegramBot, err := bot.NewBot(cfg.Telegram.BotToken, sourceRepo, tokenRepo, listener)
	if err != nil {
		log.Fatal("bot creation failed", "error", err)
	}
	go telegramBot.Start()
	listener.SetNotifier(telegramBot)
	logger.Infof("bot started with token: %s", cfg.Telegram.BotToken)

	<-ctx.Done()
}
