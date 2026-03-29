package repository

import (
	"context"

	"github.com/rezadeveloper97/telegrambot-core/internal/domain/entity"
	"github.com/rezadeveloper97/telegrambot-core/internal/domain/valueobject"
)

type UserRepository interface {
	FindByID(ctx context.Context, id valueobject.UserID) (*entity.User, error)
	FindByChatID(ctx context.Context, chatID valueobject.ChatID) (*entity.User, error)
	Save(ctx context.Context, user *entity.User) error
}
