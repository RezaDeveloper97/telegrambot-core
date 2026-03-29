package entity

import (
	"time"

	"github.com/rezadeveloper97/telegrambot-core/internal/domain/valueobject"
)

type User struct {
	id        valueobject.UserID
	chatID    valueobject.ChatID
	username  string
	lang      valueobject.Language
	createdAt time.Time
}

func NewUser(id valueobject.UserID, chatID valueobject.ChatID, username string, lang valueobject.Language) *User {
	return &User{
		id:        id,
		chatID:    chatID,
		username:  username,
		lang:      lang,
		createdAt: time.Now(),
	}
}

func ReconstructUser(id valueobject.UserID, chatID valueobject.ChatID, username string, lang valueobject.Language, createdAt time.Time) *User {
	return &User{
		id:        id,
		chatID:    chatID,
		username:  username,
		lang:      lang,
		createdAt: createdAt,
	}
}

func (u *User) ID() valueobject.UserID       { return u.id }
func (u *User) ChatID() valueobject.ChatID    { return u.chatID }
func (u *User) Username() string              { return u.username }
func (u *User) Lang() valueobject.Language     { return u.lang }
func (u *User) CreatedAt() time.Time          { return u.createdAt }
func (u *User) SetLang(lang valueobject.Language) { u.lang = lang }
