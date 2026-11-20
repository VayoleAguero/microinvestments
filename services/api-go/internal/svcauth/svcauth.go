// Package svcauth — аутентификация запросов «шлюз → микросервис» (E9).
//
// Шлюз подписывает каждый проксируемый запрос ключом конкретного сервиса (HMAC-SHA256).
// Подпись покрывает метод, путь с query, время, одноразовый nonce, адрес клиента, X-Request-ID,
// Authorization, Idempotency-Key и SHA-256 тела. Микросервис принимает /api/* только с верной
// подписью не старше MaxSkew и с ещё не виденным nonce: обойти шлюз (прямой вызов из соседнего
// контейнера), подменить адрес клиента для лимитера, изменить запрос по пути или повторить
// перехваченный запрос (replay) нельзя без ключа этого сервиса.
// Ключи у сервисов разные: утечка ключа одного сервиса не открывает вызов остальных.
package svcauth

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/httpx"
)

// Заголовки внутренней подписи. Шлюз удаляет любые входящие X-Internal-* от клиента.
const (
	HeaderPrefix    = "X-Internal-"
	HeaderTimestamp = "X-Internal-Timestamp"
	HeaderNonce     = "X-Internal-Nonce"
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

// nonceLen — длина nonce в hex (128 бит случайности).
const nonceLen = 32

// maxNonces — потолок кэша nonce одного сервиса. Записи добавляются только для запросов с верной
// подписью (то есть от шлюза, за его лимитером), поэтому потолок — страховка памяти: при
// переполнении сервис отказывает (fail closed), а не забывает виденные nonce.
const maxNonces = 200_000

// BodyHash — SHA-256 тела в hex (тело пустое — хэш пустой строки).
func BodyHash(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

func newNonce() string {
	var b [nonceLen / 2]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("svcauth: crypto/rand: " + err.Error()) // без случайности подписывать нельзя
	}
	return hex.EncodeToString(b[:])
}

func canonical(r *http.Request, ts, nonce, clientIP, bodyHash string) []byte {
	authSum := sha256.Sum256([]byte(r.Header.Get("Authorization")))
	var b strings.Builder
	for _, part := range []string{
		"v2",
		r.Method,
		r.URL.RequestURI(),
		ts,
		nonce,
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
// Каждый вызов выдаёт новый nonce, поэтому два одинаковых запроса подписываются по-разному.
func Sign(r *http.Request, key []byte, clientIP, bodyHash string, now time.Time) {
	ts := strconv.FormatInt(now.Unix(), 10)
	nonce := newNonce()
	r.Header.Set(HeaderTimestamp, ts)
	r.Header.Set(HeaderNonce, nonce)
	r.Header.Set(HeaderClientIP, clientIP)
	r.Header.Set(HeaderBodyHash, bodyHash)
	r.Header.Set(HeaderSignature, mac(key, canonical(r, ts, nonce, clientIP, bodyHash)))
}

// Ошибки проверки — только для логов; клиенту отдаётся общий 403.
var (
	ErrMissing   = errors.New("missing internal signature")
	ErrExpired   = errors.New("internal signature expired")
	ErrBadBody   = errors.New("body hash mismatch")
	ErrSignature = errors.New("bad internal signature")
	ErrReplay    = errors.New("internal request replayed")
)

// Verify проверяет подпись и тело. Тело читается (≤ 64 КиБ + 1) и возвращается для замены r.Body.
// Повтор nonce Verify не проверяет — это делает Middleware, у которой есть память о nonce.
func Verify(r *http.Request, key []byte, now time.Time) (clientIP string, body []byte, err error) {
	ts := r.Header.Get(HeaderTimestamp)
	nonce := r.Header.Get(HeaderNonce)
	sig := r.Header.Get(HeaderSignature)
	clientIP = r.Header.Get(HeaderClientIP)
	bodyHash := r.Header.Get(HeaderBodyHash)
	if ts == "" || sig == "" || bodyHash == "" || len(nonce) != nonceLen || net.ParseIP(clientIP) == nil {
		return "", nil, ErrMissing
	}
	sec, err := strconv.ParseInt(ts, 10, 64)
	if err != nil {
		return "", nil, ErrMissing
	}
	if d := now.Sub(time.Unix(sec, 0)); d > MaxSkew || d < -MaxSkew {
		return "", nil, ErrExpired
	}
	expected := mac(key, canonical(r, ts, nonce, clientIP, bodyHash))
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

// nonceCache помнит nonce принятых запросов, пока их подпись может быть ещё действительна.
type nonceCache struct {
	mu     sync.Mutex
	seen   map[string]time.Time // nonce → момент, после которого подпись с ним в любом случае просрочена
	purged time.Time
}

// remember записывает nonce; false — nonce уже был (повтор) или кэш переполнен.
func (c *nonceCache) remember(nonce string, now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if now.Sub(c.purged) > MaxSkew || len(c.seen) >= maxNonces {
		for n, exp := range c.seen {
			if now.After(exp) {
				delete(c.seen, n)
			}
		}
		c.purged = now
	}
	if exp, ok := c.seen[nonce]; ok && !now.After(exp) {
		return false
	}
	if len(c.seen) >= maxNonces {
		return false
	}
	// Подпись с меткой ts принимается до ts+MaxSkew, а ts может опережать часы сервиса на MaxSkew.
	c.seen[nonce] = now.Add(2 * MaxSkew)
	return true
}

// Middleware пропускает в сервис только подписанные шлюзом запросы. Неподписанный, изменённый
// или повторённый запрос → 403 FORBIDDEN без деталей; причина пишется в лог (без значений ключей).
func Middleware(key []byte, now func() time.Time) httpx.Middleware {
	if now == nil {
		now = time.Now
	}
	nonces := &nonceCache{seen: map[string]time.Time{}}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			at := now()
			ip, body, err := Verify(r, key, at)
			if err == nil && !nonces.remember(r.Header.Get(HeaderNonce), at) {
				err = ErrReplay
			}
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
