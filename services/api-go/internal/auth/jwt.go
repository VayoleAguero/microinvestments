package auth

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// TokenIssuer выпускает и проверяет access JWT, подписанные EdDSA (Ed25519, E9).
//
// Асимметричная подпись разделяет права: выпускать токены может только auth-service (у него
// закрытый ключ), шлюз и остальные сервисы получают лишь открытый ключ и умеют только проверять.
// Компрометация любого сервиса, кроме auth, не даёт подделать токен другого пользователя.
type TokenIssuer struct {
	private  ed25519.PrivateKey // nil — только проверка
	public   ed25519.PublicKey
	issuer   string
	audience string
	ttl      time.Duration
	now      func() time.Time
}

// NewTokenIssuer создаёт выпускающий и проверяющий объект (auth-service). Открытый ключ
// выводится из закрытого. Длину и формат ключа проверяет config.
func NewTokenIssuer(private ed25519.PrivateKey, issuer, audience string, ttl time.Duration) *TokenIssuer {
	pub, _ := private.Public().(ed25519.PublicKey)
	return &TokenIssuer{private: private, public: pub, issuer: issuer, audience: audience, ttl: ttl, now: time.Now}
}

// NewTokenVerifier создаёт объект, который только проверяет токены (шлюз и сервисы, кроме auth).
func NewTokenVerifier(public ed25519.PublicKey, issuer, audience string, ttl time.Duration) *TokenIssuer {
	return &TokenIssuer{public: public, issuer: issuer, audience: audience, ttl: ttl, now: time.Now}
}

// TTL — срок жизни токена.
func (t *TokenIssuer) TTL() time.Duration { return t.ttl }

// ErrCannotIssue — у процесса нет закрытого ключа (выпуск токенов — только в auth-service).
var ErrCannotIssue = errors.New("token signing key is not configured")

// Issue выпускает токен с claims sub, iat, exp, iss, aud, jti.
func (t *TokenIssuer) Issue(userID uuid.UUID) (string, error) {
	if len(t.private) != ed25519.PrivateKeySize {
		return "", ErrCannotIssue
	}
	now := t.now().UTC()
	claims := jwt.RegisteredClaims{
		Subject:   userID.String(),
		Issuer:    t.issuer,
		Audience:  jwt.ClaimStrings{t.audience},
		IssuedAt:  jwt.NewNumericDate(now),
		NotBefore: jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(t.ttl)),
		ID:        uuid.NewString(),
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims).SignedString(t.private)
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}
	return signed, nil
}

// ErrInvalidToken — любая проблема с токеном (детали не раскрываются клиенту).
var ErrInvalidToken = errors.New("invalid token")

// Parse проверяет подпись, алгоритм (только EdDSA — отсекает alg=none, HS256 с открытым ключом
// в роли секрета и прочую подмену), iss, aud, exp и возвращает UUID пользователя из sub.
func (t *TokenIssuer) Parse(raw string) (uuid.UUID, error) {
	if len(t.public) != ed25519.PublicKeySize {
		return uuid.Nil, ErrInvalidToken
	}
	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{jwt.SigningMethodEdDSA.Alg()}),
		jwt.WithIssuer(t.issuer),
		jwt.WithAudience(t.audience),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithLeeway(30*time.Second),
		jwt.WithTimeFunc(t.now),
	)
	claims := &jwt.RegisteredClaims{}
	tok, err := parser.ParseWithClaims(raw, claims, func(*jwt.Token) (any, error) { return t.public, nil })
	if err != nil || !tok.Valid {
		return uuid.Nil, ErrInvalidToken
	}
	if claims.ID == "" {
		return uuid.Nil, ErrInvalidToken
	}
	id, err := uuid.Parse(claims.Subject)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, ErrInvalidToken
	}
	return id, nil
}
