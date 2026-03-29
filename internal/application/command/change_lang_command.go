package command

import (
	"context"

	"github.com/rezadeveloper97/telegrambot-core/internal/application/port"
	"github.com/rezadeveloper97/telegrambot-core/internal/domain/repository"
	"github.com/rezadeveloper97/telegrambot-core/internal/domain/valueobject"
)

type ChangeLangCommand struct {
	sessions repository.SessionRepository
	sender   port.TelegramSender
	t        port.Translator
}

func NewChangeLangCommand(
	sessions repository.SessionRepository,
	sender port.TelegramSender,
	t port.Translator,
) *ChangeLangCommand {
	return &ChangeLangCommand{sessions: sessions, sender: sender, t: t}
}

type ChangeLangInput struct {
	UserID   int64
	ChatID   int64
	LangCode string
}

func (c *ChangeLangCommand) Execute(ctx context.Context, input ChangeLangInput) error {
	userID, err := valueobject.NewUserID(input.UserID)
	if err != nil {
		return err
	}

	lang, err := valueobject.NewLanguage(input.LangCode)
	if err != nil {
		return err
	}

	session, err := c.sessions.FindOrCreate(ctx, userID)
	if err != nil {
		return err
	}

	session.SetLang(lang)
	if err := c.sessions.Save(ctx, session); err != nil {
		return err
	}

	return c.sender.SendMessage(ctx, input.ChatID,
		c.t.T("lang_changed", lang.Code()))
}
