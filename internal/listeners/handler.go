package listeners

import (
	"context"
	"fmt"
	"kolsnipe/internal/logger"
	"kolsnipe/internal/storage"
	"strconv"
	"strings"

	"github.com/amarnathcjd/gogram/telegram"
)

func (l *TelegramListener) messageHandler(m *telegram.NewMessage) error {
	if m.Text() == "" {
		return nil
	}

	if !l.channelMgr.Exists(m.ChatID()) {
		return nil
	}

	var (
		address    string
		blockchain Blockchain
	)

	if strings.Contains(m.Text(), "dexscreener.com") {
		chain, pairID, err := ExtractPairInfo(m.Text())
		if err != nil {
			return err
		}

		tokenAddress, err := GetTokenAddress(chain, pairID)
		if err != nil {
			return err
		}

		blockchain = chain
		address = tokenAddress
	} else {
		if address = solanaAddressRegex.FindString(m.Text()); address != "" {
			blockchain = Solana
		} else if address = bscAddressRegex.FindString(m.Text()); address != "" {
			blockchain = BSC
		} else {
			logger.Debugf("address not found")
			return nil
		}
	}

	return l.handleFoundAddress(m, address, blockchain)
}

func (l *TelegramListener) handleFoundAddress(m *telegram.NewMessage, address string, chain Blockchain) error {
	logger.Debugf("new token detected: %s chain: %s", address, chain)

	exists, err := l.tokenRepo.AddToken(
		context.Background(),
		address,
		string(chain),
		strconv.FormatInt(m.ChatID(), 10),
		int64(m.Date()),
	)
	if err != nil {
		logger.Errorf("failed to process token: %v", err)
		return err
	}
	if !exists {
		logger.Debugf("token already exists: %s", address)
		return nil
	}

	if l.config != nil && chain == Solana && l.config.Telegram.TradeBots.Solana != "" {
		logger.Debugf("sending to trade bot: %s", address)
		l.Client.SendMessage(l.config.Telegram.TradeBots.Solana, address)
	} else if l.config != nil && chain == BSC && l.config.Telegram.TradeBots.BSC != "" {
		l.Client.SendMessage(l.config.Telegram.TradeBots.BSC, address)
	} else {
		logger.Warnf("no trade bot configured for %s", chain)
	}

	source, err := l.getSource(m)
	if err != nil {
		return err
	}

	return l.sendNotification(source, m, address, chain)
}

func (l *TelegramListener) getSource(m *telegram.NewMessage) (*storage.Source, error) {
	source, err := l.sourceRepo.GetByID(context.Background(), strconv.FormatInt(m.ChatID(), 10))
	if err != nil {
		return l.sourceRepo.GetByID(context.Background(), strconv.FormatInt(m.SenderID(), 10))
	}
	return source, nil
}

func (l *TelegramListener) sendNotification(source *storage.Source, m *telegram.NewMessage, address string, chain Blockchain) error {
	if l.notifier == nil {
		return nil
	}

	msg := formatNotificationMessage(source, m, address, chain)
	return l.notifier.SendNotification(source.UserChatID, msg)
}

func formatNotificationMessage(source *storage.Source, m *telegram.NewMessage, address string, chain Blockchain) string {
	return fmt.Sprintf(
		"🔥 <b>Новый %s токен обнаружен!</b>\n"+
			"├ Адрес: <code>%s</code>\n"+
			"├ Источник: %s\n"+
			"└ Ссылка: %s\n\n",
		strings.ToUpper(string(chain)),
		address,
		source.Username,
		generateMessageLink(source.SourceID, m.ChatID()),
	)
}

func generateMessageLink(sourceID string, msgID int64) string {
	baseID := strings.TrimPrefix(sourceID, "-100")
	return fmt.Sprintf("https://t.me/c/%s/%d", baseID, msgID)
}
