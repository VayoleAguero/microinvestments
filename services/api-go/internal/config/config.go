// Package config читает и проверяет конфигурацию из окружения при старте (fail fast).
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// ExampleJWTSecret — значение из .env.example; запрещено вне dev.
const ExampleJWTSecret = "replace_with_at_least_32_random_bytes_base64"

// MinJWTSecretBytes — минимальная длина секрета HS256 (256 бит).
const MinJWTSecretBytes = 32

// Config — конфигурация Go API.
type Config struct {
	AppEnv         string
	Addr           string
	DatabaseURL    string
	JWTSecret      []byte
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
}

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

// Load читает конфигурацию из окружения процесса.
func Load() (Config, error) { return LoadFrom(os.LookupEnv) }

// LoadFrom читает конфигурацию через lookup. Ошибки не содержат значений секретов.
func LoadFrom(lookup LookupFunc) (Config, error) {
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

	c := Config{
		AppEnv:         get("APP_ENV", "dev"),
		Addr:           get("API_ADDR", ":8080"),
		DatabaseURL:    required("DATABASE_URL"),
		JWTIssuer:      required("JWT_ISSUER"),
		JWTAudience:    required("JWT_AUDIENCE"),
		CalculationURL: required("CALCULATION_URL"),
		MarketDataURL:  get("MARKET_DATA_URL", DefaultMarketDataURL),
		PassPercent:    intVal("PASS_PERCENT", 60, 1, 100),
		AuthRatePerMin: intVal("RATE_LIMIT_AUTH_PER_MIN", 5, 1, 1000),
		LogLevel:       get("LOG_LEVEL", "info"),
		Argon2: Argon2Params{
			MemoryKiB: uint32(intVal("ARGON2_MEMORY_KIB", 65536, 1024, 1<<20)),
			Time:      uint32(intVal("ARGON2_TIME", 2, 1, 10)),
			Threads:   uint8(intVal("ARGON2_THREADS", 1, 1, 16)),
		},
	}

	switch c.AppEnv {
	case "dev", "test", "prod":
	default:
		errs = append(errs, errors.New("APP_ENV must be one of dev, test, prod"))
	}

	secret := required("JWT_SECRET")
	if secret != "" {
		if len(secret) < MinJWTSecretBytes {
			errs = append(errs, fmt.Errorf("JWT_SECRET must be at least %d bytes", MinJWTSecretBytes))
		}
		if c.AppEnv == "prod" && secret == ExampleJWTSecret {
			errs = append(errs, errors.New("JWT_SECRET must not be the example value in prod"))
		}
		c.JWTSecret = []byte(secret)
	}

	ttl, err := time.ParseDuration(get("JWT_TTL", "15m"))
	if err != nil || ttl < time.Minute || ttl > 24*time.Hour {
		errs = append(errs, errors.New("JWT_TTL must be a duration between 1m and 24h"))
		ttl = 15 * time.Minute
	}
	c.JWTTTL = ttl

	if c.CalculationURL != "" {
		u, err := url.Parse(c.CalculationURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			errs = append(errs, errors.New("CALCULATION_URL must be an absolute http(s) URL"))
		} else {
			c.CalculationURL = strings.TrimRight(c.CalculationURL, "/")
		}
	}

	if c.MarketDataURL != MarketDataOff {
		u, err := url.Parse(c.MarketDataURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			errs = append(errs, errors.New("MARKET_DATA_URL must be an absolute http(s) URL or off"))
		} else {
			c.MarketDataURL = strings.TrimRight(c.MarketDataURL, "/")
		}
	}

	if c.DatabaseURL != "" && c.AppEnv == "prod" && strings.Contains(c.DatabaseURL, "change_me_dev_only") {
		errs = append(errs, errors.New("DATABASE_URL must not use the example password in prod"))
	}

	if len(errs) > 0 {
		return Config{}, errors.Join(errs...)
	}
	return c, nil
}
