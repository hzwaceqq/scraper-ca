package bot

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
)

func (b *Bot) registerCallbacks() {
	b.handler.HandleCallbackQuery(b.handleCallback)
}

func (b *Bot) handleCallback(bot *telego.Bot, query telego.CallbackQuery) {
	if strings.HasPrefix(query.Data, "confirm_add:") {
		parts := strings.Split(query.Data, ":")
		if len(parts) != 3 {
			return
		}

		channelID := parts[1]
		title := parts[2]

		exists, err := b.sourceRepo.GetByID(context.Background(), channelID)
		if exists != nil {
			_, _ = bot.EditMessageText(&telego.EditMessageTextParams{
				ChatID:    tu.ID(query.Message.GetChat().ID),
				MessageID: query.Message.GetMessageID(),
				Text:      "⚠️ Этот канал уже добавлен",
			})
			return
		}

		err = b.sourceRepo.AddSource(
			context.Background(),
			channelID,
			title,
			strconv.FormatInt(query.Message.GetChat().ID, 10),
		)

		if err != nil {
			return
		}

		_, _ = bot.EditMessageText(&telego.EditMessageTextParams{
			ChatID:    tu.ID(query.Message.GetChat().ID),
			MessageID: query.Message.GetMessageID(),
			Text:      fmt.Sprintf("✅ Источник %s (ID: %s) добавлен", title, channelID),
			ParseMode: telego.ModeMarkdown,
		})

		return
	}

	if query.Data == "cancel_add" {
		_, _ = bot.EditMessageText(&telego.EditMessageTextParams{
			ChatID:    tu.ID(query.Message.GetChat().ID),
			MessageID: query.Message.GetMessageID(),
			Text:      "🚫 Добавление отменено",
		})
	}
}
