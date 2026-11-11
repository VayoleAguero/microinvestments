// Package auth — пароли (Argon2id), JWT, rate limit, регистрация/вход и auth middleware.
package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"

	"microinvest/api/internal/config"
)

const (
	saltLen = 16
	keyLen  = 32
)

var errBadHash = errors.New("malformed password hash")

// Hasher хэширует и проверяет пароли Argon2id в PHC-формате:
// $argon2id$v=19$m=<KiB>,t=<iter>,p=<threads>$<b64 salt>$<b64 key>
type Hasher struct {
	params config.Argon2Params
	dummy  string // хэш для выравнивания времени ответа при несуществующем email
}

// NewHasher создаёт хэшер и заранее вычисляет «пустой» хэш.
func NewHasher(p config.Argon2Params) (*Hasher, error) {
	h := &Hasher{params: p}
	dummy, err := h.Hash("dummy-password-for-timing-equalization")
	if err != nil {
		return nil, err
	}
	h.dummy = dummy
	return h, nil
}

// Hash возвращает PHC-строку с индивидуальной солью.
func (h *Hasher) Hash(password string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("read salt: %w", err)
	}
	key := argon2.IDKey([]byte(password), salt, h.params.Time, h.params.MemoryKiB, h.params.Threads, keyLen)
	enc := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, h.params.MemoryKiB, h.params.Time, h.params.Threads,
		enc.EncodeToString(salt), enc.EncodeToString(key)), nil
}

// Verify сравнивает пароль с PHC-хэшем за постоянное время (параметры берутся из хэша).
func (h *Hasher) Verify(password, encoded string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, errBadHash
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, errBadHash
	}
	var memory, iterations uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &threads); err != nil {
		return false, errBadHash
	}
	if memory == 0 || iterations == 0 || threads == 0 || memory > 1<<21 || iterations > 64 {
		return false, errBadHash
	}
	enc := base64.RawStdEncoding
	salt, err := enc.DecodeString(parts[4])
	if err != nil || len(salt) < 8 {
		return false, errBadHash
	}
	want, err := enc.DecodeString(parts[5])
	if err != nil || len(want) < 16 || len(want) > 64 {
		return false, errBadHash
	}
	got := argon2.IDKey([]byte(password), salt, iterations, memory, threads, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}

// VerifyDummy тратит то же время, что и настоящая проверка, всегда возвращая false.
func (h *Hasher) VerifyDummy(password string) {
	_, _ = h.Verify(password, h.dummy)
}
