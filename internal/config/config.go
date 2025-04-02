package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type TelegramConfig struct {
	ApiID     int       `yaml:"api_id"`
	ApiHash   string    `yaml:"api_hash"`
	BotToken  string    `yaml:"bot_token"`
	TradeBots TradeBots `yaml:"trade_bots"`
}

type TradeBots struct {
	Solana string `yaml:"solana"`
	BSC    string `yanl:"bsc"`
}

type DatabaseConfig struct {
	Path string `yaml:"path"`
}

type Config struct {
	Telegram TelegramConfig `yaml:"telegram"`
	Database DatabaseConfig `yaml:"database"`
	Debug    bool           `yaml:"debug"`
}

var Cfg *Config

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	err = yaml.Unmarshal(data, &Cfg)
	return Cfg, err
}
