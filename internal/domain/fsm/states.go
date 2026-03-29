package fsm

type State string

const (
	StateIdle         State = "idle"
	StateAwaitingLang State = "awaiting_lang"
	StateMainMenu     State = "main_menu"
	// Add your bot-specific states below:
	// StateAwaitingPhone  State = "awaiting_phone"
	// StateConfirmOrder   State = "confirm_order"
)
