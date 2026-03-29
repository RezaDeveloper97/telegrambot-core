package i18n

import (
	"strings"

	"github.com/rezadeveloper97/telegrambot-core/internal/application/port"
)

type Translator struct {
	messages map[string]map[string]string
	fallback string
}

func NewTranslator(localesDir string, fallback string) (*Translator, error) {
	messages, err := LoadLocales(localesDir)
	if err != nil {
		return nil, err
	}
	return &Translator{messages: messages, fallback: fallback}, nil
}

var _ port.Translator = (*Translator)(nil)

func (t *Translator) T(key string, lang string, args ...map[string]string) string {
	msg, ok := t.messages[lang][key]
	if !ok {
		msg, ok = t.messages[t.fallback][key]
		if !ok {
			return key
		}
	}
	if len(args) > 0 {
		for k, v := range args[0] {
			msg = strings.ReplaceAll(msg, "{"+k+"}", v)
		}
	}
	return msg
}
