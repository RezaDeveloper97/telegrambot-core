package valueobject

import "errors"

type Language struct{ code string }

var supported = map[string]bool{"en": true, "fa": true, "ar": true}

func NewLanguage(code string) (Language, error) {
	if !supported[code] {
		return Language{}, errors.New("unsupported language: " + code)
	}
	return Language{code: code}, nil
}

func DefaultLanguage() Language   { return Language{code: "en"} }
func (l Language) Code() string   { return l.code }
func (l Language) String() string { return l.code }
