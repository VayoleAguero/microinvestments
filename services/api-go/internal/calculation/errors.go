// Package calculation — HTTP-клиент внутреннего Rust Calculation Service (мастер-план §7.1, §8.4).
// Rust получает только 4 параметра расчёта — без user_id, токенов и прочих PII. Повторов нет.
package calculation

import (
	"errors"
	"fmt"
)

// ErrUnavailable — расчётный сервис недоступен: тайм-аут 2 s, отказ соединения, DNS, ответ 5xx.
// Go отвечает клиенту 503 CALCULATION_UNAVAILABLE.
var ErrUnavailable = errors.New("calculation service unavailable")

// ErrBadGateway — ответ Rust нарушает контракт (битый JSON, лишние поля, неверные точки,
// числа вместо строк, > 512 KiB, неожиданный 4xx). Go отвечает 502 BAD_GATEWAY без частичного успеха.
var ErrBadGateway = errors.New("calculation service contract violation")

// ValidationError — Rust отклонил вход (422): код VALIDATION_ERROR или OUT_OF_RANGE и поле.
type ValidationError struct {
	Code  string
	Field string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("calculation rejected input: %s (field %q)", e.Code, e.Field)
}

// contractError уточняет причину ErrBadGateway для логов (имя нарушенной проверки).
type contractError struct {
	check string
	cause error
}

func (e *contractError) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("%v: %s: %v", ErrBadGateway, e.check, e.cause)
	}
	return fmt.Sprintf("%v: %s", ErrBadGateway, e.check)
}

func (e *contractError) Unwrap() error { return ErrBadGateway }

// Check — имя нарушенной проверки контракта (для логов).
func (e *contractError) Check() string { return e.check }

func violation(check string, cause error) error { return &contractError{check: check, cause: cause} }

// unavailableError сохраняет причину недоступности для логов.
type unavailableError struct{ cause error }

func (e *unavailableError) Error() string { return fmt.Sprintf("%v: %v", ErrUnavailable, e.cause) }
func (e *unavailableError) Unwrap() error { return ErrUnavailable }

func unavailable(cause error) error { return &unavailableError{cause: cause} }

// ViolatedCheck возвращает имя нарушенной проверки, если err — нарушение контракта.
func ViolatedCheck(err error) (string, bool) {
	var ce *contractError
	if errors.As(err, &ce) {
		return ce.check, true
	}
	return "", false
}
