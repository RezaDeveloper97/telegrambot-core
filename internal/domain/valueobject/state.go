package valueobject

import "github.com/rezadeveloper97/telegrambot-core/internal/domain/fsm"

// State wraps fsm.State as a value object for use in entities.
type State struct {
	value fsm.State
}

func NewState(s fsm.State) State   { return State{value: s} }
func (s State) Value() fsm.State   { return s.value }
func (s State) String() string     { return string(s.value) }
