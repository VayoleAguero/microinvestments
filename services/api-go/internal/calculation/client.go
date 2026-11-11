package calculation

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"strings"
	"time"

	"microinvest/api/internal/httpx"
	"microinvest/api/internal/money"
)

// Бюджеты вызова (§6.5, §8.4).
const (
	// Timeout — общий потолок вызова Go→Rust, включая установку соединения и чтение тела.
	Timeout = 2 * time.Second
	// DialTimeout — установка TCP-соединения.
	DialTimeout = 500 * time.Millisecond
	// MaxResponseBytes — предел тела ответа Rust; больше — нарушение контракта.
	MaxResponseBytes = 512 << 10
	// HealthTimeout — информационная проверка /healthz Rust из /readyz Go.
	HealthTimeout = 300 * time.Millisecond

	calculatePath = "/internal/v1/calculate"
	healthPath    = "/healthz"
)

// Input — параметры учебного расчёта (уже проверенные Go).
type Input struct {
	InitialAmount        money.Kopecks
	PeriodicContribution money.Kopecks
	Months               int
	AnnualRate           Rate
}

// Point — точка прогноза.
type Point struct {
	Month            int
	TotalContributed money.Kopecks
	EstimatedValue   money.Kopecks
}

// Forecast — проверенный ответ Rust.
type Forecast struct {
	Input               Input
	TotalContributed    money.Kopecks
	EstimatedFinalValue money.Kopecks
	Points              []Point
}

// Client — клиент Rust Calculation Service. Безопасен для конкурентного использования.
type Client struct {
	baseURL string
	http    *http.Client
}

// NewClient создаёт клиент с собственным Transport (никакого http.DefaultClient).
func NewClient(baseURL string) *Client {
	transport := &http.Transport{
		Proxy:                 nil, // внутренний вызов не идёт через прокси окружения
		DialContext:           (&net.Dialer{Timeout: DialTimeout, KeepAlive: 30 * time.Second}).DialContext,
		ResponseHeaderTimeout: Timeout,
		MaxIdleConnsPerHost:   16,
		IdleConnTimeout:       60 * time.Second,
		ForceAttemptHTTP2:     false,
	}
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http: &http.Client{
			Transport: transport,
			Timeout:   Timeout,
			// Редиректы внутреннего сервиса не ожидаются: не следовать им.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// wireRequest — тело запроса к Rust: только 4 поля, строки в каноническом виде.
type wireRequest struct {
	InitialAmount        string `json:"initial_amount"`
	PeriodicContribution string `json:"periodic_contribution"`
	Months               int    `json:"months"`
	AnnualRatePercent    string `json:"annual_rate_percent"`
}

type wirePoint struct {
	Month            int    `json:"month"`
	TotalContributed string `json:"total_contributed"`
	EstimatedValue   string `json:"estimated_value"`
}

type wireResponse struct {
	InitialAmount        string      `json:"initial_amount"`
	PeriodicContribution string      `json:"periodic_contribution"`
	Months               int         `json:"months"`
	AnnualRatePercent    string      `json:"annual_rate_percent"`
	TotalContributed     string      `json:"total_contributed"`
	EstimatedFinalValue  string      `json:"estimated_final_value"`
	Points               []wirePoint `json:"points"`
}

type wireError struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
		Details *struct {
			Field string `json:"field"`
		} `json:"details"`
		RequestID string `json:"request_id"`
	} `json:"error"`
}

// Calculate выполняет один вызов POST /internal/v1/calculate (без повторов) и строго
// проверяет ответ. Ошибки: ErrUnavailable, ErrBadGateway (через errors.Is), *ValidationError.
func (c *Client) Calculate(ctx context.Context, in Input) (Forecast, error) {
	ctx, cancel := context.WithTimeout(ctx, Timeout)
	defer cancel()

	body, err := json.Marshal(wireRequest{
		InitialAmount:        in.InitialAmount.String(),
		PeriodicContribution: in.PeriodicContribution.String(),
		Months:               in.Months,
		AnnualRatePercent:    in.AnnualRate.String(),
	})
	if err != nil {
		return Forecast{}, fmt.Errorf("marshal calculation request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+calculatePath, bytes.NewReader(body))
	if err != nil {
		return Forecast{}, fmt.Errorf("build calculation request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if rid := httpx.RequestID(ctx); rid != "" {
		req.Header.Set("X-Request-ID", rid) // единственная «сквозная» метка; никаких данных пользователя
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return Forecast{}, unavailable(err) // тайм-аут, отказ соединения, DNS, отмена
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, MaxResponseBytes+1))
	if err != nil {
		// Обрыв или тайм-аут во время чтения тела — сервис не ответил полностью.
		return Forecast{}, unavailable(err)
	}
	if len(raw) > MaxResponseBytes {
		return Forecast{}, violation("response_too_large", nil)
	}

	switch {
	case resp.StatusCode == http.StatusOK:
		if !isJSON(resp.Header.Get("Content-Type")) {
			return Forecast{}, violation("content_type", nil)
		}
		var w wireResponse
		if err := decodeStrict(raw, &w); err != nil {
			return Forecast{}, violation("decode", err)
		}
		return verify(in, w)
	case resp.StatusCode == http.StatusUnprocessableEntity:
		return Forecast{}, validationFrom(raw)
	case resp.StatusCode >= 500:
		return Forecast{}, unavailable(fmt.Errorf("status %d", resp.StatusCode))
	default:
		// 413 и прочие коды: Go отправил то, чего Rust не ждёт, — ошибка контракта.
		return Forecast{}, violation(fmt.Sprintf("unexpected_status_%d", resp.StatusCode), nil)
	}
}

// Healthy — информационная проверка GET /healthz Rust (для /readyz Go); тайм-аут 300 мс.
func (c *Client) Healthy(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, HealthTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+healthPath, nil)
	if err != nil {
		return false
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
	return resp.StatusCode == http.StatusOK
}

func validationFrom(raw []byte) error {
	var w wireError
	if err := decodeStrict(raw, &w); err != nil {
		return violation("error_decode", err)
	}
	code := w.Error.Code
	if code != "VALIDATION_ERROR" && code != "OUT_OF_RANGE" {
		return violation("error_code", nil)
	}
	ve := &ValidationError{Code: code}
	if w.Error.Details != nil {
		ve.Field = w.Error.Details.Field
	}
	return ve
}

func decodeStrict(raw []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if dec.More() {
		return fmt.Errorf("trailing data after JSON object")
	}
	return nil
}

func isJSON(ct string) bool {
	mt, _, err := mime.ParseMediaType(ct)
	return err == nil && strings.EqualFold(mt, "application/json")
}
