package telegram

import (
	"context"
	"encoding/json"

	"github.com/rezadeveloper97/telegrambot-core/internal/application/port"
)

type Sender struct {
	client *Client
}

func NewSender(client *Client) *Sender {
	return &Sender{client: client}
}

// Compile-time check that Sender implements TelegramSender.
var _ port.TelegramSender = (*Sender)(nil)

func (s *Sender) SendMessage(_ context.Context, chatID int64, text string) error {
	_, err := s.client.Call("sendMessage", map[string]interface{}{
		"chat_id": chatID,
		"text":    text,
	})
	return err
}

func (s *Sender) SendKeyboard(_ context.Context, chatID int64, text string, rows [][]string) error {
	keyboard := make([][]map[string]string, len(rows))
	for i, row := range rows {
		keyboard[i] = make([]map[string]string, len(row))
		for j, btn := range row {
			keyboard[i][j] = map[string]string{"text": btn}
		}
	}

	replyMarkup, _ := json.Marshal(map[string]interface{}{
		"keyboard":        keyboard,
		"resize_keyboard": true,
	})

	_, err := s.client.Call("sendMessage", map[string]interface{}{
		"chat_id":      chatID,
		"text":         text,
		"reply_markup": json.RawMessage(replyMarkup),
	})
	return err
}

func (s *Sender) SendInlineKeyboard(_ context.Context, chatID int64, text string, rows [][]port.InlineButton) error {
	keyboard := make([][]map[string]interface{}, len(rows))
	for i, row := range rows {
		keyboard[i] = make([]map[string]interface{}, len(row))
		for j, btn := range row {
			b := map[string]interface{}{"text": btn.Text}
			if btn.Data != "" {
				b["callback_data"] = btn.Data
			}
			if btn.URL != "" {
				b["url"] = btn.URL
			}
			keyboard[i][j] = b
		}
	}

	replyMarkup, _ := json.Marshal(map[string]interface{}{
		"inline_keyboard": keyboard,
	})

	_, err := s.client.Call("sendMessage", map[string]interface{}{
		"chat_id":      chatID,
		"text":         text,
		"reply_markup": json.RawMessage(replyMarkup),
	})
	return err
}

func (s *Sender) AnswerCallback(_ context.Context, callbackID string) error {
	_, err := s.client.Call("answerCallbackQuery", map[string]interface{}{
		"callback_query_id": callbackID,
	})
	return err
}

func (s *Sender) DeleteMessage(_ context.Context, chatID int64, messageID int) error {
	_, err := s.client.Call("deleteMessage", map[string]interface{}{
		"chat_id":    chatID,
		"message_id": messageID,
	})
	return err
}
