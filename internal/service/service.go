package service

import "github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"

func Parse(str string) []byte {
	if isMorse(str) {
		return []byte(morse.ToText(str))
	}
	return []byte(morse.ToMorse(str))
}

func isMorse(str string) bool {
	runes := []rune(str)
	for _, r := range runes {
		if r != '.' && r != '-' && r != ' ' {
			return false
		}
	}
	return true
}
