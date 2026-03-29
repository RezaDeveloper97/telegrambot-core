package command

import (
	"context"
	"strings"

	"github.com/rezadeveloper97/telegrambot-core/internal/application/port"
	"github.com/rezadeveloper97/telegrambot-core/internal/domain/entity"
	"github.com/rezadeveloper97/telegrambot-core/internal/domain/fsm"
	"github.com/rezadeveloper97/telegrambot-core/internal/domain/repository"
	"github.com/rezadeveloper97/telegrambot-core/internal/domain/valueobject"
)

type HandleMessage struct {
	sessions repository.SessionRepository
	sender   port.TelegramSender
	t        port.Translator
	machine  *fsm.Machine
}

func NewHandleMessage(
	sessions repository.SessionRepository,
	sender port.TelegramSender,
	t port.Translator,
	machine *fsm.Machine,
) *HandleMessage {
	return &HandleMessage{sessions: sessions, sender: sender, t: t, machine: machine}
}

type MessageInput struct {
	UserID   int64
	ChatID   int64
	Username string
	Text     string
}

func (h *HandleMessage) Execute(ctx context.Context, input MessageInput) error {
	userID, _ := valueobject.NewUserID(input.UserID)
	session, err := h.sessions.FindOrCreate(ctx, userID)
	if err != nil {
		return err
	}

	lang := session.Lang().Code()
	event := resolveEvent(input.Text, session.State())

	newState, err := h.machine.Transition(session.State(), event, fsm.TransitionContext{
		UserID:  input.UserID,
		Payload: input.Text,
	})

	if err != nil {
		return h.sender.SendMessage(ctx, input.ChatID, h.t.T("unknown_command", lang))
	}

	session.SetState(newState)

	// When language is chosen, update the session language
	if event == "lang_chosen" {
		if langVO, err := valueobject.NewLanguage(resolveLangCode(input.Text)); err == nil {
			session.SetLang(langVO)
		}
	}

	if err := h.sessions.Save(ctx, session); err != nil {
		return err
	}

	return h.respond(ctx, input.ChatID, session)
}

func (h *HandleMessage) respond(ctx context.Context, chatID int64, session *entity.Session) error {
	lang := session.Lang().Code()
	switch session.State() {
	case fsm.StateAwaitingLang:
		return h.sender.SendKeyboard(ctx, chatID,
			h.t.T("choose_language", lang),
			[][]string{{"English", "فارسی", "العربية"}},
		)
	case fsm.StateMainMenu:
		return h.sender.SendKeyboard(ctx, chatID,
			h.t.T("main_menu", lang),
			[][]string{{h.t.T("btn_help", lang), h.t.T("btn_settings", lang)}},
		)
	}
	return nil
}

func resolveEvent(text string, _ fsm.State) string {
	text = strings.TrimSpace(strings.ToLower(text))
	switch {
	case text == "/start":
		return "start"
	case text == "english" || text == "en":
		return "lang_chosen"
	case text == "فارسی" || text == "fa":
		return "lang_chosen"
	case text == "العربية" || text == "ar":
		return "lang_chosen"
	default:
		return text
	}
}

func resolveLangCode(text string) string {
	text = strings.TrimSpace(strings.ToLower(text))
	switch text {
	case "english", "en":
		return "en"
	case "فارسی", "fa":
		return "fa"
	case "العربية", "ar":
		return "ar"
	default:
		return "en"
	}
}
