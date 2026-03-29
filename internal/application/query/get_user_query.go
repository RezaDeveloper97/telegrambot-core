package query

import (
	"context"

	"github.com/rezadeveloper97/telegrambot-core/internal/domain/entity"
	"github.com/rezadeveloper97/telegrambot-core/internal/domain/repository"
	"github.com/rezadeveloper97/telegrambot-core/internal/domain/valueobject"
)

type GetUserQuery struct {
	users repository.UserRepository
}

func NewGetUserQuery(users repository.UserRepository) *GetUserQuery {
	return &GetUserQuery{users: users}
}

func (q *GetUserQuery) Execute(ctx context.Context, userID int64) (*entity.User, error) {
	id, err := valueobject.NewUserID(userID)
	if err != nil {
		return nil, err
	}
	return q.users.FindByID(ctx, id)
}
