package memory

import (
	"context"
	"sync"

	"github.com/rezadeveloper97/telegrambot-core/internal/domain/entity"
	"github.com/rezadeveloper97/telegrambot-core/internal/domain/repository"
	"github.com/rezadeveloper97/telegrambot-core/internal/domain/valueobject"
)

type SessionRepository struct {
	mu       sync.RWMutex
	sessions map[int64]*entity.Session
}

func NewSessionRepository() *SessionRepository {
	return &SessionRepository{sessions: make(map[int64]*entity.Session)}
}

var _ repository.SessionRepository = (*SessionRepository)(nil)

func (r *SessionRepository) FindOrCreate(_ context.Context, userID valueobject.UserID) (*entity.Session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	session, ok := r.sessions[userID.Value()]
	if !ok {
		session = entity.NewSession(userID, valueobject.DefaultLanguage())
		r.sessions[userID.Value()] = session
	}
	return session, nil
}

func (r *SessionRepository) Save(_ context.Context, session *entity.Session) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sessions[session.UserID().Value()] = session
	return nil
}
