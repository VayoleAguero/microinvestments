// Package apperr описывает ошибки прикладного уровня, независимые от HTTP.
// Сервисный слой возвращает *Error, HTTP-слой отображает Kind в статус и код (мастер-план §4.3).
package apperr

import (
	"errors"
	"fmt"
)

// Kind — категория ошибки.
type Kind int

const (
	KindInternal Kind = iota
	KindValidation
	KindMalformedJSON
	KindUnauthenticated
	KindForbidden
	KindNotFound
	KindConflict
	KindIdempotencyConflict
	KindRateLimited
	KindPayloadTooLarge
	KindOutOfRange
	KindCalculationUnavailable
	KindBadGateway
	KindModuleLocked
	KindMarketUnavailable
	KindServiceUnavailable
)

// Error — прикладная ошибка с безопасным для клиента сообщением.
type Error struct {
	Kind    Kind
	Message string // сообщение для пользователя (рус.), без деталей реализации
	Field   string // имя поля для details.field (необязательно)
	// RetryAfterSeconds — для KindRateLimited.
	RetryAfterSeconds int
	// Cause — внутренняя причина, только для логов.
	Cause error
}

func (e *Error) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

func (e *Error) Unwrap() error { return e.Cause }

// As извлекает *Error из цепочки.
func As(err error) (*Error, bool) {
	var ae *Error
	if errors.As(err, &ae) {
		return ae, true
	}
	return nil, false
}

// Validation — ошибка валидации конкретного поля.
func Validation(field string) *Error {
	return &Error{Kind: KindValidation, Message: "Проверьте введённые данные", Field: field}
}

// ValidationMsg — ошибка валидации с уточнённым сообщением.
func ValidationMsg(field, msg string) *Error {
	return &Error{Kind: KindValidation, Message: msg, Field: field}
}

func MalformedJSON() *Error {
	return &Error{Kind: KindMalformedJSON, Message: "Некорректный JSON"}
}

func PayloadTooLarge() *Error {
	return &Error{Kind: KindPayloadTooLarge, Message: "Слишком большой запрос"}
}

func Unauthenticated(msg string) *Error {
	if msg == "" {
		msg = "Требуется вход в систему"
	}
	return &Error{Kind: KindUnauthenticated, Message: msg}
}

func NotFound() *Error {
	return &Error{Kind: KindNotFound, Message: "Ресурс не найден"}
}

func Conflict(msg string) *Error {
	return &Error{Kind: KindConflict, Message: msg}
}

func IdempotencyConflict() *Error {
	return &Error{Kind: KindIdempotencyConflict, Message: "Этот ключ уже использован для другой операции"}
}

func RateLimited(retryAfter int) *Error {
	return &Error{Kind: KindRateLimited, Message: "Слишком много попыток, попробуйте позже", RetryAfterSeconds: retryAfter}
}

func OutOfRange(msg string) *Error {
	if msg == "" {
		msg = "Результат расчёта выходит за допустимый диапазон сумм"
	}
	return &Error{Kind: KindOutOfRange, Message: msg}
}

func CalculationUnavailable(cause error) *Error {
	return &Error{Kind: KindCalculationUnavailable, Message: "Расчёт временно недоступен, попробуйте позже", Cause: cause}
}

func BadGateway(cause error) *Error {
	return &Error{Kind: KindBadGateway, Message: "Некорректный ответ расчётного сервиса", Cause: cause}
}

// Internal оборачивает неожиданную ошибку; клиент увидит только общий текст.
func Internal(cause error) *Error {
	return &Error{Kind: KindInternal, Message: "Внутренняя ошибка", Cause: cause}
}

// MarketUnavailable — биржевые данные недоступны (E8): касается только подбора покупок.
func MarketUnavailable(cause error) *Error {
	return &Error{Kind: KindMarketUnavailable, Message: "Данные биржи временно недоступны, попробуйте позже", Cause: cause}
}

// ModuleLocked — учебный модуль заблокирован: предыдущий урок курса ещё не пройден.
func ModuleLocked() *Error {
	return &Error{Kind: KindModuleLocked, Message: "Сначала пройдите предыдущий урок"}
}

// ServiceUnavailable — внутренний микросервис не ответил шлюзу (E9): касается только его маршрутов.
func ServiceUnavailable(cause error) *Error {
	return &Error{Kind: KindServiceUnavailable, Message: "Сервис временно недоступен, попробуйте позже", Cause: cause}
}

// Forbidden — запрос отклонён политикой доступа (например, обход шлюза, E9).
func Forbidden(msg string) *Error {
	if msg == "" {
		msg = "Доступ запрещён"
	}
	return &Error{Kind: KindForbidden, Message: msg}
}
