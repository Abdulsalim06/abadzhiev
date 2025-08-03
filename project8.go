package main

import (
	"strings"
)

func hasMinimumLength(password string, min int) bool {
	return len(password) >= min
}

func hasUpper(password string) bool {
	return password != strings.ToLower(password)
}

func ratePassword(password string) string {
	if hasUpper(password) && hasLowerCase(password) && hasMinimumLength(password, 8) {
		return "Сложный пароль"
	} else if hasUpper(password) && hasMinimumLength(password, 8) || hasLowerCase(password) && hasMinimumLength(password, 8) || hasUpper(password) && hasLowerCase(password) {
		return "Средний пароль"
	} else if hasLowerCase(password) || hasMinimumLength(password, 8) || hasUpper(password) {
		return "Слабый пароль"
	} else {
		return "Пароль недостаточно безопасен, придумайте новый"
	}
}

func hasLowerCase(password string) bool {
	return password != strings.ToUpper(password)
}
