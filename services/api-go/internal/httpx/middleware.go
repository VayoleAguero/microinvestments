package httpx

import (
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/google/uuid"

	"microinvest/api/internal/apperr"
)

// Middleware — обёртка обработчика.
type Middleware func(http.Handler) http.Handler

// Chain применяет middleware в порядке перечисления (первый — внешний).
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// RequestIDMiddleware принимает валидный UUID из X-Request-ID или генерирует новый.
func RequestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if parsed, err := uuid.Parse(id); err != nil || len(id) != 36 {
			id = uuid.NewString()
		} else {
			id = parsed.String()
		}
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(WithRequestID(r.Context(), id)))
	})
}

// RecoverMiddleware превращает panic в 500 без деталей для клиента; стек — только в лог.
func RecoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				if rec == http.ErrAbortHandler {
					panic(rec)
				}
				slog.ErrorContext(r.Context(), "panic recovered",
					"request_id", RequestID(r.Context()), "panic", rec, "stack", string(debug.Stack()))
				WriteError(w, r, apperr.Internal(nil))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// SecurityHeaders — базовые заголовки для JSON API.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cache-Control", "no-store")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		// JSON API не отдаёт активного содержимого: запрет загрузки ресурсов и встраивания (E9).
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (s *statusRecorder) WriteHeader(code int) {
	if s.status == 0 {
		s.status = code
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	n, err := s.ResponseWriter.Write(b)
	s.bytes += n
	return n, err
}

// LoggingMiddleware пишет одну JSON-строку на запрос. Без тела, заголовков Authorization и query.
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w}
		ctx, li := withLogInfo(r.Context())
		r = r.WithContext(ctx)
		next.ServeHTTP(rec, r)
		status := rec.status
		if status == 0 {
			status = http.StatusOK
		}
		route := li.pattern
		if route == "" {
			route = r.Pattern
		}
		if route == "" {
			route = "unmatched" // сырой путь не пишем: в нём могут быть ID
		}
		attrs := []any{
			"request_id", RequestID(r.Context()),
			"method", r.Method,
			"route", route,
			"status", status,
			"duration_ms", float64(time.Since(start).Microseconds()) / 1000.0,
			"bytes", rec.bytes,
		}
		if li.userID != uuid.Nil {
			attrs = append(attrs, "user_id", li.userID.String())
		}
		slog.InfoContext(r.Context(), "request", attrs...)
	})
}

// RoutePattern запоминает шаблон маршрута (r.Pattern, без конкретных ID) для access-лога.
// Оборачивает каждый маршрут внутри ServeMux.
func RoutePattern(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if li := logInfoFrom(r.Context()); li != nil {
			li.pattern = r.Pattern
		}
		next.ServeHTTP(w, r)
	})
}
