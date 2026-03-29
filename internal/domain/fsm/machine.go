package fsm

import "errors"

type TransitionContext struct {
	UserID  int64
	Payload string
}

type Transition struct {
	From   State
	Event  string
	To     State
	Guard  func(ctx TransitionContext) bool // nil = always allowed
	Action func(ctx TransitionContext)      // optional side-effect inside domain
}

type Machine struct {
	transitions []Transition
}

func NewMachine(transitions []Transition) *Machine {
	return &Machine{transitions: transitions}
}

func (m *Machine) Transition(current State, event string, ctx TransitionContext) (State, error) {
	for _, t := range m.transitions {
		if t.From == current && t.Event == event {
			if t.Guard != nil && !t.Guard(ctx) {
				continue
			}
			if t.Action != nil {
				t.Action(ctx)
			}
			return t.To, nil
		}
	}
	return current, errors.New("no valid transition")
}
