package config

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"
)

// otherPub — открытый ключ другой пары (не соответствует ExampleJWTPrivateKey).
const otherPub = "Cw0Ey68dYpwiLkiOaAmeQv9ZufW+QEotqn08HnXhxC8="

func env(m map[string]string) LookupFunc {
	return func(k string) (string, bool) { v, ok := m[k]; return v, ok }
}

func valid() map[string]string {
	return map[string]string{
		"DATABASE_URL":    "postgres://u:p@localhost:5432/db",
		"JWT_PRIVATE_KEY": ExampleJWTPrivateKey,
		"JWT_ISSUER":      "microinvest-edu",
		"JWT_AUDIENCE":    "microinvest-mobile",
		"CALCULATION_URL": "http://calculation-rust:8081/",
	}
}

func TestLoadValidDefaults(t *testing.T) {
	c, err := LoadFrom(env(valid()))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.JWTTTL != 15*time.Minute || c.PassPercent != 60 || c.AuthRatePerMin != 5 || c.Addr != ":8080" {
		t.Fatalf("unexpected defaults: %+v", c)
	}
	if c.CalculationURL != "http://calculation-rust:8081" {
		t.Fatalf("trailing slash must be trimmed: %q", c.CalculationURL)
	}
}

func TestLoadFailsFast(t *testing.T) {
	cases := map[string]func(m map[string]string){
		"missing private key":    func(m map[string]string) { delete(m, "JWT_PRIVATE_KEY") },
		"short private key":      func(m map[string]string) { m["JWT_PRIVATE_KEY"] = "c2hvcnQ=" },
		"private key not base64": func(m map[string]string) { m["JWT_PRIVATE_KEY"] = strings.Repeat("!", 44) },
		"public key mismatch":    func(m map[string]string) { m["JWT_PUBLIC_KEY"] = otherPub },
		"blank private key":      func(m map[string]string) { m["JWT_PRIVATE_KEY"] = "   " },
		"missing db":             func(m map[string]string) { delete(m, "DATABASE_URL") },
		"missing issuer":         func(m map[string]string) { delete(m, "JWT_ISSUER") },
		"bad calc url":           func(m map[string]string) { m["CALCULATION_URL"] = "calculation-rust:8081" },
		"bad ttl":                func(m map[string]string) { m["JWT_TTL"] = "forever" },
		"bad pass percent":       func(m map[string]string) { m["PASS_PERCENT"] = "0" },
		"bad env":                func(m map[string]string) { m["APP_ENV"] = "staging" },
		"example key in prod":    func(m map[string]string) { m["APP_ENV"] = "prod" },
		"example db pw in prod": func(m map[string]string) {
			m["APP_ENV"] = "prod"
			m["DATABASE_URL"] = "postgres://u:change_me_dev_only@db/x"
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			m := valid()
			mutate(m)
			if _, err := LoadFrom(env(m)); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestErrorDoesNotLeakSecret(t *testing.T) {
	m := valid()
	m["JWT_PRIVATE_KEY"] = "tiny-secret-value"
	_, err := LoadFrom(env(m))
	if err == nil || strings.Contains(err.Error(), "tiny-secret-value") {
		t.Fatalf("error must not contain secret: %v", err)
	}
}

// E9: каждый процесс получает только свои переменные; лишние не требуются, нужные — обязательны.
func TestLoadServiceRequirements(t *testing.T) {
	key := func(c string) string { return strings.Repeat(c, 32) }
	base := func() map[string]string {
		return map[string]string{
			"JWT_PUBLIC_KEY": ExampleJWTPublicKey, "JWT_ISSUER": "microinvest-edu", "JWT_AUDIENCE": "microinvest-mobile",
		}
	}
	gw := base()
	for i, n := range []string{"AUTH", "PORTFOLIO", "PROJECTION", "LEARNING"} {
		gw[n+"_SERVICE_URL"] = "http://" + strings.ToLower(n) + "-service:8080/"
		gw[n+"_SERVICE_KEY"] = key(string(rune('a' + i)))
	}
	c, err := LoadService(ServiceGateway, env(gw))
	if err != nil {
		t.Fatalf("gateway без DATABASE_URL должен загружаться: %v", err)
	}
	if len(c.Upstreams) != 4 || c.Upstreams[0].URL != "http://auth-service:8080" || c.DatabaseURL != "" ||
		c.GatewayRatePerSec != 50 || c.GatewayBurst != 100 {
		t.Fatalf("gateway: %+v", c)
	}
	dup := map[string]string{}
	for k, v := range gw {
		dup[k] = v
	}
	dup["LEARNING_SERVICE_KEY"] = dup["AUTH_SERVICE_KEY"]
	if _, err := LoadService(ServiceGateway, env(dup)); err == nil {
		t.Error("одинаковые ключи двух сервисов должны отклоняться")
	}
	dup["LEARNING_SERVICE_KEY"] = ExampleJWTPublicKey
	if _, err := LoadService(ServiceGateway, env(dup)); err == nil {
		t.Error("ключ, совпадающий с ключом JWT, должен отклоняться")
	}

	svc := base()
	svc["DATABASE_URL"] = "postgres://svc_learning:p@db/x"
	svc["INTERNAL_AUTH_KEY"] = key("k")
	c, err = LoadService(ServiceLearning, env(svc))
	if err != nil {
		t.Fatalf("learning без CALCULATION_URL должен загружаться: %v", err)
	}
	if c.CalculationURL != "" || c.MarketDataURL != MarketDataOff || c.PassPercent != 60 {
		t.Fatalf("learning получил чужие настройки: %+v", c)
	}
	if _, err := LoadService(ServiceProjection, env(svc)); err == nil {
		t.Error("projection без CALCULATION_URL должен падать")
	}
	delete(svc, "INTERNAL_AUTH_KEY")
	if _, err := LoadService(ServiceLearning, env(svc)); err == nil {
		t.Error("микросервис без INTERNAL_AUTH_KEY должен падать")
	}
	svc["INTERNAL_AUTH_KEY"] = "replace_with_32_bytes_minimum_internal_key"
	svc["APP_ENV"] = "prod"
	if _, err := LoadService(ServiceLearning, env(svc)); err == nil {
		t.Error("ключ-пример в prod должен отклоняться")
	}
	if _, err := LoadService("monolith", env(svc)); err == nil {
		t.Error("неизвестный сервис должен отклоняться")
	}
}

// E9: закрытый ключ JWT — только у auth-service; у шлюза и остальных — лишь открытый.
func TestJWTKeysLeastPrivilege(t *testing.T) {
	auth := map[string]string{
		"JWT_PRIVATE_KEY": ExampleJWTPrivateKey, "JWT_PUBLIC_KEY": ExampleJWTPublicKey,
		"JWT_ISSUER": "i", "JWT_AUDIENCE": "a", "DATABASE_URL": "postgres://svc_auth:p@db/x",
		"INTERNAL_AUTH_KEY": strings.Repeat("k", 32),
	}
	c, err := LoadService(ServiceAuth, env(auth))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.JWTPrivateKey) == 0 || base64.StdEncoding.EncodeToString(c.JWTPublicKey) != ExampleJWTPublicKey {
		t.Fatal("auth-service: открытый ключ должен выводиться из закрытого")
	}
	svc := map[string]string{
		"JWT_PUBLIC_KEY": ExampleJWTPublicKey, "JWT_ISSUER": "i", "JWT_AUDIENCE": "a",
		"DATABASE_URL": "postgres://svc_learning:p@db/x", "INTERNAL_AUTH_KEY": strings.Repeat("k", 32),
	}
	c, err = LoadService(ServiceLearning, env(svc))
	if err != nil || c.JWTPrivateKey != nil || len(c.JWTPublicKey) != 32 {
		t.Fatalf("learning: %v %+v", err, c)
	}
	svc["JWT_PRIVATE_KEY"] = ExampleJWTPrivateKey
	if _, err := LoadService(ServiceLearning, env(svc)); err == nil {
		t.Error("закрытый ключ JWT у сервиса, кроме auth, должен отклоняться")
	}
	delete(svc, "JWT_PRIVATE_KEY")
	svc["APP_ENV"] = "prod"
	svc["INTERNAL_AUTH_KEY"] = strings.Repeat("q", 32)
	if _, err := LoadService(ServiceLearning, env(svc)); err == nil {
		t.Error("открытый ключ из .env.example в prod должен отклоняться")
	}
}
