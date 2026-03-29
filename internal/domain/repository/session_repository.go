package repository

import (
	"context"

	"github.com/rezadeveloper97/telegrambot-core/internal/domain/entity"
	"github.com/rezadeveloper97/telegrambot-core/internal/domain/valueobject"
)

type SessionRepository interface {
	FindOrCreate(ctx context.Context, userID valueobject.UserID) (*entity.Session, error)
	Save(ctx context.Context, session *entity.Session) error
}
