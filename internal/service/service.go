package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func IfMorse(text string) (string, error) {
	checkText := strings.ContainsAny(text, "-.")
	if text == "" {
		return "", errors.New("передана пустая строка")
	}
	if !checkText {
		result := morse.ToMorse(text)
		if result == "" {
			return "", errors.New("ошибка конвертации: результат - пустая строка")
		}
		return result, nil
	}
	checkSymbol := " .-"
	for _, sym := range text {
		if !strings.ContainsRune(checkSymbol, sym) {
			result := morse.ToMorse(text)
			if result == "" {
				return "", errors.New("ошибка конвертации: результат - пустая строка")
			}
			return result, nil
		}
	}
	result := morse.ToText(text)
	if result == "" {
		return "", errors.New("ошибка конвертации: результат - пустая строка")
	}
	return result, nil
}
