package port

type Translator interface {
	T(key string, lang string, args ...map[string]string) string
}
