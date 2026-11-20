// Package config читает и проверяет конфигурацию из окружения при старте (fail fast).
package config

import (
	"crypto/ed25519"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Ключи access JWT (EdDSA, Ed25519, E9) — base64 (std) от 32 байт: JWT_PRIVATE_KEY — seed
// закрытого ключа (только auth-service), JWT_PUBLIC_KEY — открытый ключ (шлюз и остальные).
// Пара из .env.example запрещена при APP_ENV=prod: её закрытый ключ опубликован в Git.
// Новая пара: go run ./cmd/jwtkeygen.
const (
	ExampleJWTPrivateKey = "0/LmGf15QnRioK/PdnVPZx8ZUVunXVXpllK6aIkGuSU="
	ExampleJWTPublicKey  = "loMRq0vc2vxAdQhdbQUdswx6/Iws13cw8cHma7u48Cc="
)

// MinKeyBytes — минимальная длина ключей HMAC «шлюз → сервис» (256 бит).
const MinKeyBytes = 32

// Config — конфигурация Go-сервиса (шлюза или микросервиса, E9).
type Config struct {
	// Service — какой процесс читает конфигурацию (см. Service*); от него зависят обязательные поля.
	Service     string
	AppEnv      string
	Addr        string
	DatabaseURL string
	// JWTPrivateKey — закрытый ключ подписи токенов; есть только у auth-service (и ServiceAll).
	JWTPrivateKey ed25519.PrivateKey
	// JWTPublicKey — открытый ключ проверки токенов; есть у всех Go-процессов.
	JWTPublicKey   ed25519.PublicKey
	JWTIssuer      string
	JWTAudience    string
	JWTTTL         time.Duration
	CalculationURL string
	// MarketDataURL — базовый адрес MOEX ISS (E8); "off" отключает биржевые данные.
	MarketDataURL  string
	PassPercent    int
	AuthRatePerMin int
	Argon2         Argon2Params
	LogLevel       string

	// InternalKey — HMAC-ключ, которым шлюз подписывает запросы к этому микросервису (svcauth).
	InternalKey []byte
	// Upstreams — адреса и ключи микросервисов (только у шлюза).
	Upstreams []Upstream
	// GatewayRatePerSec / GatewayBurst — лимит запросов на IP клиента у шлюза; 0 — выключен.
	GatewayRatePerSec int
	GatewayBurst      int
}

// Upstream — микросервис за шлюзом.
type Upstream struct {
	Name string // auth, portfolio, projection, learning
	URL  string
	Key  []byte
}

// Процессы Go-части (E9). ServiceAll — все обработчики в одном процессе: только для
// integration-тестов (testutil), в развёртывании не используется.
const (
	ServiceAll        = "all"
	ServiceGateway    = "gateway"
	ServiceAuth       = "auth"
	ServicePortfolio  = "portfolio"
	ServiceProjection = "projection"
	ServiceLearning   = "learning"
)

// Microservices — сервисы за шлюзом в порядке маршрутизации.
var Microservices = []string{ServiceAuth, ServicePortfolio, ServiceProjection, ServiceLearning}

// ExampleInternalKeyPrefix — начало ключей-заглушек из .env.example; запрещены в prod.
const ExampleInternalKeyPrefix = "replace_with_"

// Argon2Params — параметры Argon2id.
type Argon2Params struct {
	MemoryKiB uint32
	Time      uint32
	Threads   uint8
}

// LookupFunc абстрагирует os.LookupEnv для тестов.
type LookupFunc func(string) (string, bool)

// Биржевые данные (E8).
const (
	DefaultMarketDataURL = "https://iss.moex.com/iss"
	MarketDataOff        = "off"
)

// Load читает конфигурацию процесса service из окружения.
func Load(service string) (Config, error) { return LoadService(service, os.LookupEnv) }

// LoadFrom читает конфигурацию «всё в одном процессе» (ServiceAll) — для тестов.
func LoadFrom(lookup LookupFunc) (Config, error) { return LoadService(ServiceAll, lookup) }

// LoadService читает конфигурацию через lookup. Каждый процесс требует только свои
// переменные (принцип минимальных секретов): шлюзу не нужна БД, Rust-адрес нужен лишь
// projection, ключи всех сервисов есть только у шлюза. Ошибки не содержат значений секретов.
func LoadService(service string, lookup LookupFunc) (Config, error) {
	var errs []error
	get := func(key, def string) string {
		if v, ok := lookup(key); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
		return def
	}
	required := func(key string) string {
		v := get(key, "")
		if v == "" {
			errs = append(errs, fmt.Errorf("%s is required", key))
		}
		return v
	}
	intVal := func(key string, def, min, max int) int {
		raw := get(key, strconv.Itoa(def))
		n, err := strconv.Atoi(raw)
		if err != nil || n < min || n > max {
			errs = append(errs, fmt.Errorf("%s must be an integer in [%d, %d]", key, min, max))
			return def
		}
		return n
	}
	httpURL := func(key, raw string) string {
		u, err := url.Parse(raw)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			errs = append(errs, fmt.Errorf("%s must be an absolute http(s) URL", key))
			return raw
		}
		return strings.TrimRight(raw, "/")
	}

	switch service {
	case ServiceAll, ServiceGateway, ServiceAuth, ServicePortfolio, ServiceProjection, ServiceLearning:
	default:
		return Config{}, fmt.Errorf("unknown service %q", service)
	}
	is := func(names ...string) bool {
		for _, n := range names {
			if service == n || service == ServiceAll {
				return true
			}
		}
		return false
	}

	c := Config{
		Service:       service,
		AppEnv:        get("APP_ENV", "dev"),
		Addr:          get("API_ADDR", ":8080"),
		JWTIssuer:     required("JWT_ISSUER"),
		JWTAudience:   required("JWT_AUDIENCE"),
		LogLevel:      get("LOG_LEVEL", "info"),
		MarketDataURL: MarketDataOff,
	}
	switch c.AppEnv {
	case "dev", "test", "prod":
	default:
		errs = append(errs, errors.New("APP_ENV must be one of dev, test, prod"))
	}
	prod := c.AppEnv == "prod"

	if service != ServiceGateway {
		c.DatabaseURL = required("DATABASE_URL")
		if c.DatabaseURL != "" && prod && strings.Contains(c.DatabaseURL, "change_me_dev_only") {
			errs = append(errs, errors.New("DATABASE_URL must not use the example password in prod"))
		}
	}
	if is(ServiceAuth) {
		c.AuthRatePerMin = intVal("RATE_LIMIT_AUTH_PER_MIN", 5, 1, 1000)
		c.Argon2 = Argon2Params{
			MemoryKiB: uint32(intVal("ARGON2_MEMORY_KIB", 65536, 1024, 1<<20)),
			Time:      uint32(intVal("ARGON2_TIME", 2, 1, 10)),
			Threads:   uint8(intVal("ARGON2_THREADS", 1, 1, 16)),
		}
	}
	if is(ServiceLearning) {
		c.PassPercent = intVal("PASS_PERCENT", 60, 1, 100)
	}
	if is(ServiceProjection) {
		if raw := required("CALCULATION_URL"); raw != "" {
			c.CalculationURL = httpURL("CALCULATION_URL", raw)
		}
	}
	if is(ServicePortfolio) {
		c.MarketDataURL = get("MARKET_DATA_URL", DefaultMarketDataURL)
		if c.MarketDataURL != MarketDataOff {
			u, err := url.Parse(c.MarketDataURL)
			if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
				errs = append(errs, errors.New("MARKET_DATA_URL must be an absolute http(s) URL or off"))
			} else {
				c.MarketDataURL = strings.TrimRight(c.MarketDataURL, "/")
			}
		}
	}

	// Ключи JWT: закрытый — только у auth-service, у остальных его наличие — ошибка конфигурации
	// (принцип минимальных секретов проверяется при старте, а не только в compose.yaml).
	decodeKey := func(name, raw string, size int) []byte {
		b, err := base64.StdEncoding.DecodeString(raw)
		if err != nil || len(b) != size {
			errs = append(errs, fmt.Errorf("%s must be base64 of %d bytes (go run ./cmd/jwtkeygen)", name, size))
			return nil
		}
		return b
	}
	privRaw := get("JWT_PRIVATE_KEY", "")
	pubRaw := get("JWT_PUBLIC_KEY", "")
	if is(ServiceAuth) {
		if seed := decodeKey("JWT_PRIVATE_KEY", required("JWT_PRIVATE_KEY"), ed25519.SeedSize); seed != nil {
			c.JWTPrivateKey = ed25519.NewKeyFromSeed(seed)
			c.JWTPublicKey, _ = c.JWTPrivateKey.Public().(ed25519.PublicKey)
			if prod && privRaw == ExampleJWTPrivateKey {
				errs = append(errs, errors.New("JWT_PRIVATE_KEY must not be the example value in prod"))
			}
			if pubRaw != "" {
				if pub := decodeKey("JWT_PUBLIC_KEY", pubRaw, ed25519.PublicKeySize); pub != nil &&
					subtle.ConstantTimeCompare(pub, c.JWTPublicKey) != 1 {
					errs = append(errs, errors.New("JWT_PUBLIC_KEY does not match JWT_PRIVATE_KEY"))
				}
			}
		}
	} else {
		if privRaw != "" {
			errs = append(errs, errors.New("JWT_PRIVATE_KEY must be set only for auth-service"))
		}
		if pub := decodeKey("JWT_PUBLIC_KEY", required("JWT_PUBLIC_KEY"), ed25519.PublicKeySize); pub != nil {
			c.JWTPublicKey = pub
			if prod && pubRaw == ExampleJWTPublicKey {
				errs = append(errs, errors.New("JWT_PUBLIC_KEY must not be the example value in prod"))
			}
		}
	}
	ttl, err := time.ParseDuration(get("JWT_TTL", "15m"))
	if err != nil || ttl < time.Minute || ttl > 24*time.Hour {
		errs = append(errs, errors.New("JWT_TTL must be a duration between 1m and 24h"))
		ttl = 15 * time.Minute
	}
	c.JWTTTL = ttl

	// Ключ HMAC: не короче 32 байт, не пример в prod, не совпадает с ключами JWT.
	checkKey := func(name, v string) []byte {
		if v == "" {
			return nil
		}
		if len(v) < MinKeyBytes {
			errs = append(errs, fmt.Errorf("%s must be at least %d bytes", name, MinKeyBytes))
		}
		if prod && strings.HasPrefix(v, ExampleInternalKeyPrefix) {
			errs = append(errs, fmt.Errorf("%s must not be the example value in prod", name))
		}
		if v == privRaw || v == pubRaw {
			errs = append(errs, fmt.Errorf("%s must differ from JWT keys", name))
		}
		return []byte(v)
	}
	switch service {
	case ServiceAll:
	case ServiceGateway:
		seen := map[string]string{}
		for _, name := range Microservices {
			prefix := strings.ToUpper(name) + "_SERVICE_"
			up := Upstream{Name: name}
			if raw := required(prefix + "URL"); raw != "" {
				up.URL = httpURL(prefix+"URL", raw)
			}
			key := required(prefix + "KEY")
			up.Key = checkKey(prefix+"KEY", key)
			if other, dup := seen[key]; dup && key != "" {
				errs = append(errs, fmt.Errorf("%sKEY must differ from %s", prefix, other))
			}
			seen[key] = prefix + "KEY"
			c.Upstreams = append(c.Upstreams, up)
		}
		c.GatewayRatePerSec = intVal("GATEWAY_RATE_LIMIT_PER_SEC", 50, 0, 100000)
		c.GatewayBurst = intVal("GATEWAY_RATE_LIMIT_BURST", 100, 1, 200000)
	default:
		c.InternalKey = checkKey("INTERNAL_AUTH_KEY", required("INTERNAL_AUTH_KEY"))
	}

	if len(errs) > 0 {
		return Config{}, errors.Join(errs...)
	}
	return c, nil
}
