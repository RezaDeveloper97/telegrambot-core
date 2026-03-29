package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/rezadeveloper97/telegrambot-core/internal/domain/entity"
	"github.com/rezadeveloper97/telegrambot-core/internal/domain/repository"
	"github.com/rezadeveloper97/telegrambot-core/internal/domain/valueobject"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

var _ repository.UserRepository = (*UserRepository)(nil)

func (r *UserRepository) FindByID(ctx context.Context, id valueobject.UserID) (*entity.User, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, chat_id, username, lang, created_at FROM users WHERE id = ?`, id.Value())
	return r.scanUser(row)
}

func (r *UserRepository) FindByChatID(ctx context.Context, chatID valueobject.ChatID) (*entity.User, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, chat_id, username, lang, created_at FROM users WHERE chat_id = ?`, chatID.Value())
	return r.scanUser(row)
}

func (r *UserRepository) Save(ctx context.Context, user *entity.User) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO users (id, chat_id, username, lang, created_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			chat_id    = excluded.chat_id,
			username   = excluded.username,
			lang       = excluded.lang
	`, user.ID().Value(), user.ChatID().Value(), user.Username(), user.Lang().Code(), user.CreatedAt())
	return err
}

func (r *UserRepository) scanUser(row *sql.Row) (*entity.User, error) {
	var id, chatID int64
	var username, lang string
	var createdAt time.Time

	if err := row.Scan(&id, &chatID, &username, &lang, &createdAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("scan user: %w", err)
	}

	userID, _ := valueobject.NewUserID(id)
	chatIDVO, _ := valueobject.NewChatID(chatID)
	langVO, _ := valueobject.NewLanguage(lang)

	return entity.ReconstructUser(userID, chatIDVO, username, langVO, createdAt), nil
}
