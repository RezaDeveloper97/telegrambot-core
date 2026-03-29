package port

import (
	"context"

	"github.com/rezadeveloper97/telegrambot-core/internal/domain/entity"
	"github.com/rezadeveloper97/telegrambot-core/internal/domain/valueobject"
)

type SessionPort interface {
	GetSession(ctx context.Context, userID valueobject.UserID) (*entity.Session, error)
	SaveSession(ctx context.Context, session *entity.Session) error
}
