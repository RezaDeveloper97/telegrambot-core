package port

import "context"

type TelegramSender interface {
	SendMessage(ctx context.Context, chatID int64, text string) error
	SendKeyboard(ctx context.Context, chatID int64, text string, rows [][]string) error
	SendInlineKeyboard(ctx context.Context, chatID int64, text string, rows [][]InlineButton) error
	AnswerCallback(ctx context.Context, callbackID string) error
	DeleteMessage(ctx context.Context, chatID int64, messageID int) error
}

type InlineButton struct {
	Text string
	Data string
	URL  string
}
