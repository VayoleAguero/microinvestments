// Package svcauth — аутентификация запросов «шлюз → микросервис» (E9).
//
// Шлюз подписывает каждый проксируемый запрос ключом конкретного сервиса (HMAC-SHA256).
// Подпись покрывает метод, путь с query, время, адрес клиента, X-Request-ID, Authorization,
// Idempotency-Key и SHA-256 тела. Микросервис принимает /api/* только с верной подписью
// не старше MaxSkew: обойти шлюз (прямой вызов из соседнего контейнера), подменить адрес
// клиента для лимитера или изменить запрос по пути нельзя без ключа этого сервиса.
// Ключи у сервисов разные: утечка ключа одного сервиса не открывает вызов остальных.
package svcauth

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/httpx"
)

// Заголовки внутренней подписи. Шлюз удаляет любые входящие X-Internal-* от клиента.
const (
	HeaderPrefix    = "X-Internal-"
	HeaderTimestamp = "X-Internal-Timestamp"
	HeaderClientIP  = "X-Internal-Client-Ip"
	HeaderBodyHash  = "X-Internal-Body-Sha256"
	HeaderSignature = "X-Internal-Signature"
)

// MaxSkew — допустимое расхождение часов и время жизни подписи.
const MaxSkew = 30 * time.Second

// MinKeyBytes — минимальная длина ключа HMAC (256 бит).
const MinKeyBytes = 32

// maxBody — сервисы принимают тела не больше лимита API; запас 1 байт обнаруживает превышение.
const maxBody = httpx.MaxBodyBytes

// BodyHash — SHA-256 тела в hex (тело пустое — хэш пустой строки).
func BodyHash(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

func canonical(r *http.Request, ts, clientIP, bodyHash string) []byte {
	authSum := sha256.Sum256([]byte(r.Header.Get("Authorization")))
	var b strings.Builder
	for _, part := range []string{
		"v1",
		r.Method,
		r.URL.RequestURI(),
		ts,
		clientIP,
		r.Header.Get("X-Request-ID"),
		hex.EncodeToString(authSum[:]),
		r.Header.Get("Idempotency-Key"),
		bodyHash,
	} {
		b.WriteString(part)
		b.WriteByte('\n')
	}
	return []byte(b.String())
}

func mac(key, msg []byte) string {
	m := hmac.New(sha256.New, key)
	m.Write(msg)
	return hex.EncodeToString(m.Sum(nil))
}

// Sign добавляет к исходящему запросу заголовки подписи. bodyHash — BodyHash тела запроса.
func Sign(r *http.Request, key []byte, clientIP, bodyHash string, now time.Time) {
	ts := strconv.FormatInt(now.Unix(), 10)
	r.Header.Set(HeaderTimestamp, ts)
	r.Header.Set(HeaderClientIP, clientIP)
	r.Header.Set(HeaderBodyHash, bodyHash)
	r.Header.Set(HeaderSignature, mac(key, canonical(r, ts, clientIP, bodyHash)))
}

// Ошибки проверки — только для логов; клиенту отдаётся общий 403.
var (
	ErrMissing   = errors.New("missing internal signature")
	ErrExpired   = errors.New("internal signature expired")
	ErrBadBody   = errors.New("body hash mismatch")
	ErrSignature = errors.New("bad internal signature")
)

// Verify проверяет подпись и тело. Тело читается (≤ 64 КиБ + 1) и возвращается для замены r.Body.
func Verify(r *http.Request, key []byte, now time.Time) (clientIP string, body []byte, err error) {
	ts := r.Header.Get(HeaderTimestamp)
	sig := r.Header.Get(HeaderSignature)
	clientIP = r.Header.Get(HeaderClientIP)
	bodyHash := r.Header.Get(HeaderBodyHash)
	if ts == "" || sig == "" || bodyHash == "" || net.ParseIP(clientIP) == nil {
		return "", nil, ErrMissing
	}
	sec, err := strconv.ParseInt(ts, 10, 64)
	if err != nil {
		return "", nil, ErrMissing
	}
	if d := now.Sub(time.Unix(sec, 0)); d > MaxSkew || d < -MaxSkew {
		return "", nil, ErrExpired
	}
	expected := mac(key, canonical(r, ts, clientIP, bodyHash))
	if !hmac.Equal([]byte(expected), []byte(sig)) {
		return "", nil, ErrSignature
	}
	if r.Body != nil {
		body, err = io.ReadAll(io.LimitReader(r.Body, maxBody+1))
		if err != nil {
			return "", nil, ErrBadBody
		}
	}
	if !hmac.Equal([]byte(BodyHash(body)), []byte(bodyHash)) {
		return "", nil, ErrBadBody
	}
	return clientIP, body, nil
}

// Middleware пропускает в сервис только подписанные шлюзом запросы. Неподписанный или
// изменённый запрос → 403 FORBIDDEN без деталей; причина пишется в лог (без значений ключей).
func Middleware(key []byte, now func() time.Time) httpx.Middleware {
	if now == nil {
		now = time.Now
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip, body, err := Verify(r, key, now())
			if err != nil {
				slog.WarnContext(r.Context(), "internal request rejected",
					"request_id", httpx.RequestID(r.Context()), "reason", err.Error())
				httpx.WriteError(w, r, apperr.Forbidden("Прямой доступ к сервису запрещён"))
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(body))
			r.ContentLength = int64(len(body))
			next.ServeHTTP(w, r.WithContext(httpx.WithClientIP(r.Context(), ip)))
		})
	}
}
