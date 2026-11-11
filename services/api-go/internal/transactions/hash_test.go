package transactions

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"testing"

	"github.com/google/uuid"

	"microinvest/api/internal/money"
)

var (
	userA = uuid.MustParse("11111111-1111-4111-8111-111111111111")
	userB = uuid.MustParse("22222222-2222-4222-8222-222222222222")
	portA = uuid.MustParse("33333333-3333-4333-8333-333333333333")
	portB = uuid.MustParse("44444444-4444-4444-8444-444444444444")
)

func mustKopecks(t *testing.T, s string) money.Kopecks {
	t.Helper()
	k, err := money.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestRequestHashNormalizesAmount(t *testing.T) {
	h := RequestHash(userA, portA, OperationContribution, mustKopecks(t, "15"))
	for _, s := range []string{"15.0", "15.00"} {
		if got := RequestHash(userA, portA, OperationContribution, mustKopecks(t, s)); got != h {
			t.Errorf("%q gives different hash", s)
		}
	}
	if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(h) {
		t.Fatalf("hash format: %q", h) // соответствует CHECK vt_request_hash_hex
	}
}

func TestRequestHashCanonicalForm(t *testing.T) {
	// Зафиксированная каноническая форма: изменение — это смена версии хэша.
	canon := "v1\n11111111-1111-4111-8111-111111111111\n33333333-3333-4333-8333-333333333333\nCONTRIBUTION\n1500.00"
	sum := sha256.Sum256([]byte(canon))
	if got := RequestHash(userA, portA, OperationContribution, 150000); got != hex.EncodeToString(sum[:]) {
		t.Fatalf("canonical form changed: %s", got)
	}
}

func TestRequestHashDistinguishesFields(t *testing.T) {
	base := RequestHash(userA, portA, OperationContribution, 1500)
	variants := map[string]string{
		"amount":    RequestHash(userA, portA, OperationContribution, 1501),
		"user":      RequestHash(userB, portA, OperationContribution, 1500),
		"portfolio": RequestHash(userA, portB, OperationContribution, 1500),
		"operation": RequestHash(userA, portA, "WITHDRAWAL", 1500),
	}
	for name, h := range variants {
		if h == base {
			t.Errorf("hash ignores %s", name)
		}
	}
}
