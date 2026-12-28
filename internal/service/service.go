package service

import (
	"errors"
	"strings"
	"unicode"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

var ErrEmptyInput = errors.New("empty input string")

// Эта функция написана ИИ для проверки соответствия строки формату Морзе
func isMorse(s string) bool {
	for _, r := range s {
		switch {
		case r == '.' || r == '-' || r == '/' || unicode.IsSpace(r):
			continue
		default:
			// Найдена буква, цифра или другой символ — это обычный текст
			return false
		}
	}

	return true
}

func AutoConvert(s string) (string, error) {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return "", ErrEmptyInput
	}

	if isMorse(trimmed) {
		return morse.ToText(trimmed), nil
	}

	return morse.ToMorse(trimmed), nil
}
