package memory

import (
	"context"
	"fmt"
	"sync"

	"github.com/rezadeveloper97/telegrambot-core/internal/domain/entity"
	"github.com/rezadeveloper97/telegrambot-core/internal/domain/repository"
	"github.com/rezadeveloper97/telegrambot-core/internal/domain/valueobject"
)

type UserRepository struct {
	mu    sync.RWMutex
	users map[int64]*entity.User
}

func NewUserRepository() *UserRepository {
	return &UserRepository{users: make(map[int64]*entity.User)}
}

var _ repository.UserRepository = (*UserRepository)(nil)

func (r *UserRepository) FindByID(_ context.Context, id valueobject.UserID) (*entity.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	user, ok := r.users[id.Value()]
	if !ok {
		return nil, fmt.Errorf("user not found")
	}
	return user, nil
}

func (r *UserRepository) FindByChatID(_ context.Context, chatID valueobject.ChatID) (*entity.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, user := range r.users {
		if user.ChatID().Value() == chatID.Value() {
			return user, nil
		}
	}
	return nil, fmt.Errorf("user not found")
}

func (r *UserRepository) Save(_ context.Context, user *entity.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.users[user.ID().Value()] = user
	return nil
}
