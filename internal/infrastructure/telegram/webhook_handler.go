package telegram

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/rezadeveloper97/telegrambot-core/internal/application/command"
)

type WebhookHandler struct {
	handleMsg *command.HandleMessage
}

func NewWebhookHandler(handleMsg *command.HandleMessage) *WebhookHandler {
	return &WebhookHandler{handleMsg: handleMsg}
}

func (h *WebhookHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var update Update
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	ctx := r.Context()

	switch {
	case update.Message != nil && update.Message.From != nil:
		msg := update.Message
		err := h.handleMsg.Execute(ctx, command.MessageInput{
			UserID:   msg.From.ID,
			ChatID:   msg.Chat.ID,
			Username: msg.From.Username,
			Text:     strings.TrimSpace(msg.Text),
		})
		if err != nil {
			log.Printf("[ERROR] handle message: %v", err)
		}

	case update.CallbackQuery != nil:
		cb := update.CallbackQuery
		if cb.Message != nil {
			err := h.handleMsg.Execute(ctx, command.MessageInput{
				UserID: cb.From.ID,
				ChatID: cb.Message.Chat.ID,
				Text:   cb.Data,
			})
			if err != nil {
				log.Printf("[ERROR] handle callback: %v", err)
			}
		}
	}

	w.WriteHeader(http.StatusOK)
}
