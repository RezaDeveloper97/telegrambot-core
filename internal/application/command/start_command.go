package command

import (
	"context"

	"github.com/rezadeveloper97/telegrambot-core/internal/application/port"
	"github.com/rezadeveloper97/telegrambot-core/internal/domain/entity"
	"github.com/rezadeveloper97/telegrambot-core/internal/domain/repository"
	"github.com/rezadeveloper97/telegrambot-core/internal/domain/valueobject"
)

type StartCommand struct {
	users    repository.UserRepository
	sessions repository.SessionRepository
	sender   port.TelegramSender
	t        port.Translator
}

func NewStartCommand(
	users repository.UserRepository,
	sessions repository.SessionRepository,
	sender port.TelegramSender,
	t port.Translator,
) *StartCommand {
	return &StartCommand{users: users, sessions: sessions, sender: sender, t: t}
}

type StartInput struct {
	UserID   int64
	ChatID   int64
	Username string
}

func (c *StartCommand) Execute(ctx context.Context, input StartInput) error {
	userID, err := valueobject.NewUserID(input.UserID)
	if err != nil {
		return err
	}

	chatID, err := valueobject.NewChatID(input.ChatID)
	if err != nil {
		return err
	}

	lang := valueobject.DefaultLanguage()
	user := entity.NewUser(userID, chatID, input.Username, lang)
	if err := c.users.Save(ctx, user); err != nil {
		return err
	}

	session, err := c.sessions.FindOrCreate(ctx, userID)
	if err != nil {
		return err
	}

	langCode := session.Lang().Code()
	return c.sender.SendMessage(ctx, input.ChatID,
		c.t.T("welcome", langCode, map[string]string{"name": input.Username}))
}
