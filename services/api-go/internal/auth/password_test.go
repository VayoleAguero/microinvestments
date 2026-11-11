package auth

import (
	"strings"
	"testing"

	"microinvest/api/internal/config"
)

// Сниженные параметры: тесты проверяют логику, а не стойкость.
var testParams = config.Argon2Params{MemoryKiB: 1024, Time: 1, Threads: 1}

func newTestHasher(t *testing.T) *Hasher {
	t.Helper()
	h, err := NewHasher(testParams)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestHashVerify(t *testing.T) {
	h := newTestHasher(t)
	hash, err := h.Hash("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=1024,t=1,p=1$") {
		t.Fatalf("not a PHC argon2id hash: %s", hash)
	}
	if ok, err := h.Verify("correct horse battery", hash); err != nil || !ok {
		t.Fatalf("verify correct: ok=%v err=%v", ok, err)
	}
	if ok, err := h.Verify("correct horse batterY", hash); err != nil || ok {
		t.Fatalf("verify wrong: ok=%v err=%v", ok, err)
	}
}

func TestHashUsesUniqueSalt(t *testing.T) {
	h := newTestHasher(t)
	a, _ := h.Hash("same password 123")
	b, _ := h.Hash("same password 123")
	if a == b {
		t.Fatal("two hashes of the same password must differ (salt)")
	}
}

func TestVerifyUsesParamsFromHash(t *testing.T) {
	strong, _ := NewHasher(config.Argon2Params{MemoryKiB: 2048, Time: 2, Threads: 1})
	hash, _ := strong.Hash("parameters migrate")
	if ok, _ := newTestHasher(t).Verify("parameters migrate", hash); !ok {
		t.Fatal("verify must read m/t/p from the stored hash")
	}
}

func TestVerifyMalformed(t *testing.T) {
	h := newTestHasher(t)
	for _, bad := range []string{
		"", "plain", "$argon2i$v=19$m=1024,t=1,p=1$c2FsdHNhbHQ$a2V5a2V5a2V5a2V5a2V5a2V5",
		"$argon2id$v=18$m=1024,t=1,p=1$c2FsdHNhbHQ$a2V5a2V5a2V5a2V5a2V5a2V5",
		"$argon2id$v=19$m=0,t=1,p=1$c2FsdHNhbHQ$a2V5a2V5a2V5a2V5a2V5a2V5",
		"$argon2id$v=19$m=99999999,t=1,p=1$c2FsdHNhbHQ$a2V5a2V5a2V5a2V5a2V5a2V5",
		"$argon2id$v=19$m=1024,t=1,p=1$!!!$a2V5a2V5a2V5a2V5a2V5a2V5",
	} {
		if ok, err := h.Verify("x", bad); ok || err == nil {
			t.Fatalf("%q: ok=%v err=%v, want error", bad, ok, err)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	cases := map[string]bool{
		strings.Repeat("a", 9):   false,
		strings.Repeat("a", 10):  true,
		strings.Repeat("я", 10):  true, // руны, а не байты
		strings.Repeat("a", 128): true,
		strings.Repeat("a", 129): false,
		strings.Repeat(" ", 12):  false,
		" \t \t \t \t \t\t":      false,
		"pass\xffword123":        false,
	}
	for pw, ok := range cases {
		if err := ValidatePassword(pw); (err == nil) != ok {
			t.Fatalf("%q: err=%v, want ok=%v", pw, err, ok)
		}
	}
}

func TestNormalizeEmail(t *testing.T) {
	got, err := NormalizeEmail("  Student@Example.ORG ")
	if err != nil || got != "student@example.org" {
		t.Fatalf("got %q err %v", got, err)
	}
	for _, bad := range []string{
		"", "   ", "student", "student@", "@example.org", "student@localhost",
		"Student <student@example.org>", "a b@example.org", "a@b@example.org",
		strings.Repeat("a", 250) + "@x.org",
	} {
		if _, err := NormalizeEmail(bad); err == nil {
			t.Fatalf("%q must be rejected", bad)
		}
	}
}
