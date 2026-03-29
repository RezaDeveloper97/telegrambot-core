package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/rezadeveloper97/telegrambot-core/internal/domain/entity"
	"github.com/rezadeveloper97/telegrambot-core/internal/domain/fsm"
	"github.com/rezadeveloper97/telegrambot-core/internal/domain/repository"
	"github.com/rezadeveloper97/telegrambot-core/internal/domain/valueobject"
)

type SessionRepository struct {
	db *sql.DB
}

func NewSessionRepository(db *sql.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

var _ repository.SessionRepository = (*SessionRepository)(nil)

func (r *SessionRepository) FindOrCreate(ctx context.Context, userID valueobject.UserID) (*entity.Session, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT state, lang, data FROM sessions WHERE user_id = ?`, userID.Value())

	var state, lang, dataJSON string
	err := row.Scan(&state, &lang, &dataJSON)
	if err == sql.ErrNoRows {
		session := entity.NewSession(userID, valueobject.DefaultLanguage())
		return session, r.Save(ctx, session)
	}
	if err != nil {
		return nil, fmt.Errorf("find session: %w", err)
	}

	langVO, _ := valueobject.NewLanguage(lang)
	session := entity.NewSession(userID, langVO)
	session.SetState(fsm.State(state))

	var data map[string]string
	if err := json.Unmarshal([]byte(dataJSON), &data); err == nil {
		for k, v := range data {
			session.Set(k, v)
		}
	}
	return session, nil
}

func (r *SessionRepository) Save(ctx context.Context, s *entity.Session) error {
	data, _ := json.Marshal(s.ExportData())
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO sessions (user_id, state, lang, data, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(user_id) DO UPDATE SET
			state      = excluded.state,
			lang       = excluded.lang,
			data       = excluded.data,
			updated_at = excluded.updated_at
	`, s.UserID().Value(), string(s.State()), s.Lang().Code(), string(data), time.Now())
	return err
}
