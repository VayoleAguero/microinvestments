package httpx

import (
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"

	"microinvest/api/internal/apperr"
)

// Параметры пагинации коллекций (мастер-план §6.1, решение §0.1 п.3).
const (
	DefaultLimit = 20
	MaxLimit     = 100
	// MaxOffset ограничивает OFFSET разумным пределом, чтобы запрос не заставлял БД
	// пролистывать миллионы строк; превышение — 422.
	MaxOffset = 1_000_000
)

// Page — параметры запрошенной страницы.
type Page struct {
	Limit  int
	Offset int
}

// PageResponse — единый формат коллекции `{items, limit, offset, has_more}`.
type PageResponse[T any] struct {
	Items   []T  `json:"items"`
	Limit   int  `json:"limit"`
	Offset  int  `json:"offset"`
	HasMore bool `json:"has_more"`
}

// ParsePage разбирает `limit` (1..100, по умолчанию 20) и `offset` (0..MaxOffset, по умолчанию 0).
// Значения допускаются только из десятичных цифр; иначе 422 с именем параметра.
func ParsePage(r *http.Request) (Page, error) {
	q := r.URL.Query()
	limit, err := intParam(q, "limit", DefaultLimit, 1, MaxLimit)
	if err != nil {
		return Page{}, err
	}
	offset, err := intParam(q, "offset", 0, 0, MaxOffset)
	if err != nil {
		return Page{}, err
	}
	return Page{Limit: limit, Offset: offset}, nil
}

func intParam(q map[string][]string, name string, def, lo, hi int) (int, error) {
	vals, ok := q[name]
	if !ok {
		return def, nil
	}
	if len(vals) != 1 || !digitsOnly(vals[0]) || len(vals[0]) > 9 {
		return 0, apperr.Validation(name)
	}
	n, err := strconv.Atoi(vals[0])
	if err != nil || n < lo || n > hi {
		return 0, apperr.Validation(name)
	}
	return n, nil
}

func digitsOnly(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// NewPageResponse строит ответ из строк, выбранных с LIMIT page.Limit+1:
// лишняя строка означает has_more и отбрасывается. Items никогда не nil (в JSON — []).
func NewPageResponse[T any](page Page, rows []T) PageResponse[T] {
	hasMore := len(rows) > page.Limit
	if hasMore {
		rows = rows[:page.Limit]
	}
	if rows == nil {
		rows = []T{}
	}
	return PageResponse[T]{Items: rows, Limit: page.Limit, Offset: page.Offset, HasMore: hasMore}
}

// AuthUserID возвращает UUID пользователя из контекста (sub проверенного JWT) или 401.
// Обработчики защищённых маршрутов используют только его — не тело запроса.
func AuthUserID(r *http.Request) (uuid.UUID, error) {
	id, ok := UserID(r.Context())
	if !ok {
		return uuid.Nil, apperr.Unauthenticated("")
	}
	return id, nil
}

// Timestamp форматирует время для API: UTC, ISO 8601 (RFC 3339) с точностью до секунды.
func Timestamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }
