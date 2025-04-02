package bot

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
)

func (b *Bot) registerHandlers() {
	b.handler.HandleMessage(b.handleStart, th.CommandEqual("start"))
	b.handler.HandleMessage(b.handleList, th.CommandEqual("list"))
	b.handler.HandleMessage(b.handleAdd, th.CommandEqual("add"))
	b.handler.HandleMessage(b.handleRemove, th.CommandEqual("remove"))
	b.handler.HandleMessage(b.handleForwarded, th.AnyMessage())
}

func (b *Bot) handleStart(bot *telego.Bot, msg telego.Message) {
	text := `ℹ️ Просто перешлите сообщение из канала, либо чата, чтобы добавить его в отслеживаемые источники!

🕹 Команды:
/list - Список источников
/add [id] - Добавить источник
/remove [id] - Удалить источник`

	_, _ = bot.SendMessage(tu.Message(tu.ID(msg.Chat.ID), text))
}

func (b *Bot) handleList(bot *telego.Bot, msg telego.Message) {
	sources, err := b.sourceRepo.GetSources(context.Background())
	if err != nil {
		_, _ = bot.SendMessage(tu.Message(tu.ID(msg.Chat.ID), "❌ Ошибка получения списка"))
		return
	}

	if len(sources) == 0 {
		_, _ = bot.SendMessage(tu.Message(tu.ID(msg.Chat.ID), "📭 Список источников пуст"))
		return
	}

	var sb strings.Builder
	sb.WriteString("<b>📋 Отслеживаемые источники:</b>\n\n")
	for i, s := range sources {
		sb.WriteString(fmt.Sprintf("%d. <code>%s</code>", i+1, s.SourceID))
		if s.Username != "" {
			sb.WriteString(fmt.Sprintf(" - %s", s.Username))
		}
		sb.WriteString("\n")
	}

	_, _ = bot.SendMessage(tu.Message(tu.ID(msg.Chat.ID), sb.String()).WithParseMode(telego.ModeHTML))
}

func (b *Bot) handleAdd(bot *telego.Bot, msg telego.Message) {
	args := strings.Fields(msg.Text)
	if len(args) < 2 {
		_, _ = bot.SendMessage(tu.Message(
			tu.ID(msg.Chat.ID),
			"❌ Используйте: /add [ID]",
		))
		return
	}

	strID := strings.TrimPrefix(args[1], "-100")
	channelID, err := strconv.ParseInt(strID, 10, 64)
	if err != nil {
		_, _ = bot.SendMessage(tu.Message(
			tu.ID(msg.Chat.ID),
			"❌ Неверный формат ID",
		))
		return
	}

	fullChat, err := b.telegramListener.Client.GetChannel(channelID)
	if err != nil {
		_, _ = bot.SendMessage(tu.Message(
			tu.ID(msg.Chat.ID),
			"❌ Канал не найден или нет доступа",
		))
		return
	}

	_, _ = bot.SendMessage(tu.Message(
		tu.ID(msg.Chat.ID),
		fmt.Sprintf("Добавить источник %s (ID: %d)?", fullChat.Title, fullChat.ID),
	).WithParseMode(telego.ModeMarkdown).WithReplyMarkup(
		tu.InlineKeyboard(
			tu.InlineKeyboardRow(
				tu.InlineKeyboardButton("✅ Подтвердить").
					WithCallbackData(fmt.Sprintf("confirm_add:%s:%s", strID, fullChat.Title)),
				tu.InlineKeyboardButton("❌ Отмена").
					WithCallbackData("cancel_add"),
			),
		),
	))
}

func (b *Bot) handleRemove(bot *telego.Bot, msg telego.Message) {
	args := strings.Fields(msg.Text)
	if len(args) < 2 {
		_, _ = bot.SendMessage(tu.Message(tu.ID(msg.Chat.ID), "❌ Используйте: /remove [ID источника]"))
		return
	}

	sourceID, err := strconv.ParseInt(args[1], 10, 64)
	if err != nil {
		_, _ = bot.SendMessage(tu.Message(tu.ID(msg.Chat.ID), "❌ Неверный формат ID"))
		return
	}

	if err := b.sourceRepo.DeleteSource(context.Background(), sourceID); err != nil {
		_, _ = bot.SendMessage(tu.Message(tu.ID(msg.Chat.ID), "❌ Ошибка удаления: "+err.Error()))
		return
	}

	b.telegramListener.RemoveChannel(sourceID)
	_, _ = bot.SendMessage(tu.Message(tu.ID(msg.Chat.ID), "✅ Источник удален"))
}

func (b *Bot) handleForwarded(bot *telego.Bot, msg telego.Message) {
	origin, ok := msg.ForwardOrigin.(*telego.MessageOriginChannel)
	if !ok || origin == nil {
		return
	}

	chat := origin.Chat

	strID := strings.TrimPrefix(fmt.Sprint(origin.Chat.ID), "-100")
	channelID, err := strconv.ParseInt(strID, 10, 64)
	if err != nil {
		_, _ = bot.SendMessage(tu.Message(
			tu.ID(msg.Chat.ID),
			"❌ Неверный формат ID",
		))
		return
	}

	_, _ = bot.SendMessage(tu.Message(
		tu.ID(msg.Chat.ID),
		fmt.Sprintf("Добавить источник %s (ID: %d)?", chat.Title, channelID),
	).WithReplyMarkup(tu.InlineKeyboard(
		tu.InlineKeyboardRow(
			tu.InlineKeyboardButton("✅ Добавить").WithCallbackData(
				fmt.Sprintf("confirm_add:%d:%s", channelID, chat.Title),
			),
			tu.InlineKeyboardButton("❌ Отмена").WithCallbackData("cancel_add"),
		),
	)))
}
