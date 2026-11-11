package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"microinvest/api/internal/apperr"
)

// MaxBodyBytes — предельный размер тела write-запроса (мастер-план §6.1).
const MaxBodyBytes = 64 << 10

// DecodeStrict читает JSON-объект с запретом неизвестных полей и лишних данных.
// Синтаксическая ошибка -> 400; тип/неизвестное поле -> 422 с именем поля; >64 KiB -> 413.
func DecodeStrict(w http.ResponseWriter, r *http.Request, dst any) error {
	if !isJSON(r.Header.Get("Content-Type")) {
		return apperr.ValidationMsg("Content-Type", "Ожидается Content-Type: application/json")
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxBodyBytes))
	if err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return apperr.PayloadTooLarge()
		}
		return apperr.MalformedJSON()
	}
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		if !json.Valid(trimmed) {
			return apperr.MalformedJSON()
		}
		return apperr.Validation("body")
	}
	if !json.Valid(trimmed) {
		return apperr.MalformedJSON()
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return decodeError(err)
	}
	if dec.More() {
		return apperr.MalformedJSON()
	}
	return nil
}

func decodeError(err error) error {
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		field := typeErr.Field
		if field == "" {
			field = "body"
		}
		return apperr.Validation(field)
	}
	// encoding/json: `json: unknown field "x"`
	const unknownPrefix = "json: unknown field "
	if msg := err.Error(); strings.HasPrefix(msg, unknownPrefix) {
		return apperr.Validation(strings.Trim(strings.TrimPrefix(msg, unknownPrefix), `"`))
	}
	var fe *FieldError
	if errors.As(err, &fe) {
		return apperr.Validation(fe.Field)
	}
	return apperr.MalformedJSON()
}

// FieldError возвращается кастомными UnmarshalJSON для указания поля.
type FieldError struct{ Field string }

func (e *FieldError) Error() string { return "invalid field " + e.Field }

func isJSON(contentType string) bool {
	mt, _, err := mime.ParseMediaType(contentType)
	return err == nil && strings.EqualFold(mt, "application/json")
}

// WriteJSON сериализует v. Ошибка сериализации логируется (это ошибка программы).
func WriteJSON(w http.ResponseWriter, status int, v any) {
	buf, err := json.Marshal(v)
	if err != nil {
		slog.Error("json marshal failed", "error", err.Error())
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":{"code":"INTERNAL_ERROR","message":"Внутренняя ошибка","request_id":""}}`))
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(buf)
}

// HeaderIdempotencyKey — заголовок ключа идемпотентности write-операций.
const HeaderIdempotencyKey = "Idempotency-Key"

// IdempotencyKey разбирает обязательный заголовок Idempotency-Key: ровно одно значение —
// UUID в канонической форме (36 символов). Отсутствие или иной формат → 422
// с details.field = "Idempotency-Key"; запись в БД при этом не выполняется.
func IdempotencyKey(r *http.Request) (uuid.UUID, error) {
	vals := r.Header.Values(HeaderIdempotencyKey)
	if len(vals) != 1 {
		return uuid.Nil, apperr.ValidationMsg(HeaderIdempotencyKey, "Нужен заголовок Idempotency-Key (UUID)")
	}
	id, err := uuid.Parse(vals[0])
	if err != nil || len(vals[0]) != 36 || id == uuid.Nil {
		return uuid.Nil, apperr.ValidationMsg(HeaderIdempotencyKey, "Idempotency-Key должен быть UUID")
	}
	return id, nil
}

// PathUUID разбирает UUID из параметра пути; невалидный -> 422 с именем параметра.
func PathUUID(r *http.Request, name string) (uuid.UUID, error) {
	raw := r.PathValue(name)
	id, err := uuid.Parse(raw)
	if err != nil || len(raw) != 36 {
		return uuid.Nil, apperr.Validation(name)
	}
	return id, nil
}
