// Package httpx — общий HTTP-слой: JSON, единый формат ошибок, middleware, контекст запроса.
package httpx

import (
	"context"

	"github.com/google/uuid"
)

type ctxKey int

const (
	requestIDKey ctxKey = iota
	userIDKey
	logInfoKey
	clientIPKey
)

// logInfo — изменяемые поля строки access-лога. Внутренние обработчики создают новые
// *http.Request (WithContext), поэтому внешний LoggingMiddleware узнаёт user_id и шаблон
// маршрута через этот общий объект.
type logInfo struct {
	userID  uuid.UUID
	pattern string
}

func withLogInfo(ctx context.Context) (context.Context, *logInfo) {
	li := &logInfo{}
	return context.WithValue(ctx, logInfoKey, li), li
}

func logInfoFrom(ctx context.Context) *logInfo {
	li, _ := ctx.Value(logInfoKey).(*logInfo)
	return li
}

// WithRequestID кладёт идентификатор запроса в контекст.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

// RequestID возвращает идентификатор запроса или пустую строку.
func RequestID(ctx context.Context) string {
	v, _ := ctx.Value(requestIDKey).(string)
	return v
}

// WithUserID кладёт UUID аутентифицированного пользователя (из sub токена) в контекст.
func WithUserID(ctx context.Context, id uuid.UUID) context.Context {
	if li := logInfoFrom(ctx); li != nil {
		li.userID = id
	}
	return context.WithValue(ctx, userIDKey, id)
}

// UserID возвращает UUID пользователя из контекста. Единственный источник user_id для сервисов.
func UserID(ctx context.Context) (uuid.UUID, bool) {
	v, ok := ctx.Value(userIDKey).(uuid.UUID)
	return v, ok && v != uuid.Nil
}

// WithClientIP кладёт адрес клиента, переданный шлюзом в подписанном заголовке (E9).
// Вызывается только после проверки подписи (svcauth), поэтому значению можно доверять.
func WithClientIP(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, clientIPKey, ip)
}

// ClientIP возвращает адрес клиента, подтверждённый шлюзом, или пустую строку.
func ClientIP(ctx context.Context) string {
	v, _ := ctx.Value(clientIPKey).(string)
	return v
}
