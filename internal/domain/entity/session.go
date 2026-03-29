package entity

import (
	"time"

	"github.com/rezadeveloper97/telegrambot-core/internal/domain/fsm"
	"github.com/rezadeveloper97/telegrambot-core/internal/domain/valueobject"
)

type Session struct {
	userID    valueobject.UserID
	state     fsm.State
	lang      valueobject.Language
	data      map[string]string
	updatedAt time.Time
}

func NewSession(userID valueobject.UserID, lang valueobject.Language) *Session {
	return &Session{
		userID: userID,
		state:  fsm.StateIdle,
		lang:   lang,
		data:   make(map[string]string),
	}
}

func (s *Session) State() fsm.State           { return s.state }
func (s *Session) Lang() valueobject.Language  { return s.lang }
func (s *Session) UserID() valueobject.UserID  { return s.userID }
func (s *Session) UpdatedAt() time.Time        { return s.updatedAt }

func (s *Session) SetState(state fsm.State)          { s.state = state; s.updatedAt = time.Now() }
func (s *Session) SetLang(lang valueobject.Language)  { s.lang = lang }

func (s *Session) Set(key, value string)         { s.data[key] = value }
func (s *Session) Get(key string) (string, bool) { v, ok := s.data[key]; return v, ok }
func (s *Session) ExportData() map[string]string { return s.data }
func (s *Session) Clear()                        { s.data = make(map[string]string) }
