package auth

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/repository"
)

// UserStore — хранилище пользователей (repository.Users).
type UserStore interface {
	CreateWithPortfolio(ctx context.Context, email, passwordHash string) (repository.User, error)
	ByEmail(ctx context.Context, email string) (repository.User, error)
}

// Result — успешная регистрация/вход.
type Result struct {
	UserID      uuid.UUID
	Email       string
	AccessToken string
	ExpiresIn   int // секунды
}

// Service — регистрация и вход.
type Service struct {
	users  UserStore
	hasher *Hasher
	tokens *TokenIssuer
	perKey *RateLimiter // ip|email
	perIP  *RateLimiter // только ip, порог выше
}

// NewService создаёт сервис. perKey/perIP могут быть nil (без ограничения — только для тестов).
func NewService(users UserStore, hasher *Hasher, tokens *TokenIssuer, perKey, perIP *RateLimiter) *Service {
	return &Service{users: users, hasher: hasher, tokens: tokens, perKey: perKey, perIP: perIP}
}

var errInvalidCredentials = apperr.Unauthenticated("Неверный email или пароль")

// Register создаёт пользователя и портфель (одна транзакция в репозитории) и выдаёт токен.
func (s *Service) Register(ctx context.Context, ip, rawEmail, password string) (Result, error) {
	if err := s.limit("register", ip, rawEmail); err != nil {
		return Result{}, err
	}
	email, err := NormalizeEmail(rawEmail)
	if err != nil {
		return Result{}, err
	}
	if err := ValidatePassword(password); err != nil {
		return Result{}, err
	}
	// Хэш считается до BEGIN, чтобы не держать транзакцию открытой во время Argon2id.
	hash, err := s.hasher.Hash(password)
	if err != nil {
		return Result{}, apperr.Internal(err)
	}
	user, err := s.users.CreateWithPortfolio(ctx, email, hash)
	if errors.Is(err, repository.ErrEmailTaken) {
		return Result{}, apperr.Conflict("Пользователь с таким email уже существует")
	}
	if err != nil {
		return Result{}, apperr.Internal(err)
	}
	return s.issue(user.ID, user.Email)
}

// Login проверяет пароль. Для несуществующего email и неверного пароля — одинаковый 401
// и сопоставимое время ответа (проверка против dummy-хэша).
func (s *Service) Login(ctx context.Context, ip, rawEmail, password string) (Result, error) {
	if err := s.limit("login", ip, rawEmail); err != nil {
		return Result{}, err
	}
	email, err := NormalizeEmail(rawEmail)
	if err != nil {
		return Result{}, err
	}
	if password == "" || utf8.RuneCountInString(password) > maxPasswordRunes {
		return Result{}, apperr.ValidationMsg("password", "Пароль должен содержать от 10 до 128 символов")
	}
	user, err := s.users.ByEmail(ctx, email)
	if errors.Is(err, repository.ErrNotFound) {
		s.hasher.VerifyDummy(password)
		return Result{}, errInvalidCredentials
	}
	if err != nil {
		return Result{}, apperr.Internal(err)
	}
	ok, err := s.hasher.Verify(password, user.PasswordHash)
	if err != nil {
		return Result{}, apperr.Internal(err)
	}
	if !ok {
		return Result{}, errInvalidCredentials
	}
	return s.issue(user.ID, user.Email)
}

func (s *Service) issue(id uuid.UUID, email string) (Result, error) {
	tok, err := s.tokens.Issue(id)
	if err != nil {
		return Result{}, apperr.Internal(err)
	}
	return Result{UserID: id, Email: email, AccessToken: tok, ExpiresIn: int(s.tokens.TTL().Seconds())}, nil
}

// limit учитывает каждую попытку (до валидации и хэширования, чтобы перебор не нагружал CPU).
func (s *Service) limit(action, ip, rawEmail string) error {
	if s.perIP != nil {
		if ok, retry := s.perIP.Allow(action + "|" + ip); !ok {
			return apperr.RateLimited(retry)
		}
	}
	if s.perKey != nil {
		key := action + "|" + ip + "|" + strings.ToLower(strings.TrimSpace(rawEmail))
		if ok, retry := s.perKey.Allow(key); !ok {
			return apperr.RateLimited(retry)
		}
	}
	return nil
}
