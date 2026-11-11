package auth

import (
	"net/mail"
	"strings"
	"unicode/utf8"

	"microinvest/api/internal/apperr"
)

const (
	minPasswordRunes = 10
	maxPasswordRunes = 128
	maxEmailBytes    = 254
)

// NormalizeEmail: trim + lowercase; проверка синтаксиса адреса без display name.
func NormalizeEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	if email == "" || len(email) > maxEmailBytes || strings.ContainsAny(email, " \t\r\n<>\"") {
		return "", apperr.ValidationMsg("email", "Введите корректный email")
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Name != "" || addr.Address != email {
		return "", apperr.ValidationMsg("email", "Введите корректный email")
	}
	at := strings.LastIndexByte(email, '@')
	if at <= 0 || at == len(email)-1 || !strings.Contains(email[at+1:], ".") {
		return "", apperr.ValidationMsg("email", "Введите корректный email")
	}
	return email, nil
}

// ValidatePassword: 10..128 символов, не только пробельные символы.
func ValidatePassword(pw string) error {
	if !utf8.ValidString(pw) {
		return apperr.ValidationMsg("password", "Пароль содержит недопустимые символы")
	}
	n := utf8.RuneCountInString(pw)
	if n < minPasswordRunes || n > maxPasswordRunes {
		return apperr.ValidationMsg("password", "Пароль должен содержать от 10 до 128 символов")
	}
	if strings.TrimSpace(pw) == "" {
		return apperr.ValidationMsg("password", "Пароль не может состоять только из пробелов")
	}
	return nil
}
