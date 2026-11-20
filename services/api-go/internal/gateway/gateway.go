package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"path"
	"strings"
	"sync"
	"time"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/auth"
	"microinvest/api/internal/config"
	"microinvest/api/internal/httpx"
	"microinvest/api/internal/svcauth"
)

// Тайм-ауты обращения к микросервисам. Ответ projection включает вызов Rust (≤ 2 s) и БД,
// purchase — MOEX (кэш, ≤ 5 s на снимок): 10 s с запасом укладываются в WriteTimeout шлюза (15 s).
const (
	dialTimeout           = time.Second
	responseHeaderTimeout = 10 * time.Second
	readyTimeout          = 1500 * time.Millisecond
)

type upstream struct {
	name  string
	url   *url.URL
	key   []byte
	proxy *httputil.ReverseProxy
}

// Gateway — корневой обработчик шлюза.
type Gateway struct {
	upstreams map[string]*upstream
	order     []string
	client    *http.Client
	limiter   *ipLimiter
	now       func() time.Time
	handler   http.Handler
}

type signInfoKey struct{}

type signInfo struct {
	clientIP string
	bodyHash string
}

// New собирает шлюз из конфигурации (cfg.Service == gateway). Фоновая очистка лимитера живёт до ctx.
func New(ctx context.Context, cfg config.Config) (*Gateway, error) {
	transport := &http.Transport{
		Proxy:                 nil, // внутренние вызовы никогда не идут через HTTP(S)_PROXY окружения
		DialContext:           (&net.Dialer{Timeout: dialTimeout, KeepAlive: 30 * time.Second}).DialContext,
		MaxIdleConns:          256,
		MaxIdleConnsPerHost:   64,
		IdleConnTimeout:       90 * time.Second,
		ResponseHeaderTimeout: responseHeaderTimeout,
	}
	g := &Gateway{
		upstreams: map[string]*upstream{},
		client:    &http.Client{Transport: transport, Timeout: readyTimeout},
		now:       time.Now,
	}
	for _, u := range cfg.Upstreams {
		parsed, err := url.Parse(u.URL)
		if err != nil || parsed.Host == "" {
			return nil, fmt.Errorf("upstream %s: bad url", u.Name)
		}
		up := &upstream{name: u.Name, url: parsed, key: u.Key}
		up.proxy = &httputil.ReverseProxy{
			Rewrite:        g.rewrite(up),
			Transport:      transport,
			ModifyResponse: modifyResponse,
			ErrorHandler:   g.proxyError(up.name),
			ErrorLog:       slog.NewLogLogger(slog.Default().Handler(), slog.LevelWarn),
		}
		g.upstreams[u.Name] = up
		g.order = append(g.order, u.Name)
	}
	for _, rt := range Routes {
		if g.upstreams[rt.Service] == nil {
			return nil, fmt.Errorf("route %s: no upstream %s", rt.Pattern, rt.Service)
		}
	}
	if cfg.GatewayRatePerSec > 0 {
		g.limiter = newIPLimiter(cfg.GatewayRatePerSec, cfg.GatewayBurst)
		go g.limiter.RunCleanup(ctx, time.Minute)
	}

	// Шлюз только проверяет токены: у него открытый ключ, выпускать токены он не может.
	tokens := auth.NewTokenVerifier(cfg.JWTPublicKey, cfg.JWTIssuer, cfg.JWTAudience, cfg.JWTTTL)
	requireAuth := auth.RequireAuth(tokens)
	mux := http.NewServeMux()
	mux.Handle("GET /healthz", httpx.RoutePattern(http.HandlerFunc(healthz)))
	mux.Handle("GET /readyz", httpx.RoutePattern(http.HandlerFunc(g.readyz)))
	for _, rt := range Routes {
		var h http.Handler = g.forward(g.upstreams[rt.Service])
		if !rt.Public {
			// Ранний отказ: без валидного JWT запрос не доходит до микросервиса.
			// Микросервис проверяет токен повторно (defense in depth).
			h = requireAuth(h)
		}
		mux.Handle(rt.Pattern, httpx.RoutePattern(h))
	}
	mux.Handle("/", httpx.RoutePattern(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteError(w, r, apperr.NotFound())
	})))

	g.handler = httpx.Chain(mux,
		httpx.RequestIDMiddleware,
		httpx.RecoverMiddleware,
		httpx.LoggingMiddleware,
		httpx.SecurityHeaders,
		sanitize,
		g.rateLimit,
	)
	return g, nil
}

func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) { g.handler.ServeHTTP(w, r) }

func healthz(w http.ResponseWriter, _ *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// allowedMethods — методы, которые вообще принимает шлюз; остальные (TRACE, CONNECT…) → 404.
var allowedMethods = map[string]bool{
	http.MethodGet: true, http.MethodHead: true, http.MethodPost: true, http.MethodPatch: true,
	http.MethodPut: true, http.MethodDelete: true, http.MethodOptions: true,
}

// cleanPath — путь без «//», «.», «..» и процентного кодирования, отличного от стандартного.
// Такие пути не нужны клиенту (ID — UUID) и используются для обхода маршрутизации.
func cleanPath(r *http.Request) bool {
	p := r.URL.Path
	if r.URL.RawPath != "" || p == "" || p[0] != '/' || strings.ContainsAny(p, "\\\x00") {
		return false
	}
	c := path.Clean(p)
	if strings.HasSuffix(p, "/") && p != "/" {
		c += "/"
	}
	return c == p
}

// sanitize — гигиена входящего запроса на границе: метод, путь, внутренние заголовки.
func sanitize(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !allowedMethods[r.Method] || !cleanPath(r) {
			httpx.WriteError(w, r, apperr.NotFound())
			return
		}
		for name := range r.Header {
			if strings.HasPrefix(name, svcauth.HeaderPrefix) {
				r.Header.Del(name) // клиент не может выдать себя за шлюз
			}
		}
		next.ServeHTTP(w, r)
	})
}

// clientIP — адрес TCP-соединения. Шлюз — граница системы: доверенного прокси перед ним нет,
// поэтому X-Forwarded-For клиента не читается (иначе лимиты обходятся подделкой заголовка).
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (g *Gateway) rateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if g.limiter != nil && r.URL.Path != "/healthz" && r.URL.Path != "/readyz" {
			if ok, retry := g.limiter.Allow(clientIP(r)); !ok {
				httpx.WriteError(w, r, apperr.RateLimited(retry))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// forward читает тело (≤ 64 КиБ — тот же лимит, что у сервисов), считает его хэш для подписи
// и передаёт запрос обратному прокси.
func (g *Gateway) forward(up *upstream) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > httpx.MaxBodyBytes {
			httpx.WriteError(w, r, apperr.PayloadTooLarge())
			return
		}
		var body []byte
		if r.Body != nil {
			var err error
			body, err = io.ReadAll(io.LimitReader(r.Body, httpx.MaxBodyBytes+1))
			if err != nil {
				httpx.WriteError(w, r, apperr.MalformedJSON())
				return
			}
		}
		if len(body) > httpx.MaxBodyBytes {
			httpx.WriteError(w, r, apperr.PayloadTooLarge())
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		r.ContentLength = int64(len(body))
		if len(body) == 0 {
			r.Body = http.NoBody
		}
		info := signInfo{clientIP: clientIP(r), bodyHash: svcauth.BodyHash(body)}
		up.proxy.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), signInfoKey{}, info)))
	})
}

func (g *Gateway) rewrite(up *upstream) func(*httputil.ProxyRequest) {
	return func(pr *httputil.ProxyRequest) {
		pr.SetURL(up.url)
		pr.Out.Host = up.url.Host
		for name := range pr.Out.Header {
			if strings.HasPrefix(name, svcauth.HeaderPrefix) {
				pr.Out.Header.Del(name)
			}
		}
		// Единый X-Request-ID на всём пути запроса (шлюз → сервис → Rust) для корреляции логов.
		pr.Out.Header.Set("X-Request-ID", httpx.RequestID(pr.In.Context()))
		info, _ := pr.In.Context().Value(signInfoKey{}).(signInfo)
		svcauth.Sign(pr.Out, up.key, info.clientIP, info.bodyHash, g.now())
	}
}

// Заголовки, которые выставляет сам шлюз: из ответа сервиса убираются, чтобы не дублироваться.
var gatewayOwned = []string{
	"X-Request-Id", "X-Content-Type-Options", "Cache-Control", "X-Frame-Options",
	"Referrer-Policy", "Content-Security-Policy", "Cross-Origin-Resource-Policy",
}

func modifyResponse(res *http.Response) error {
	for _, h := range gatewayOwned {
		res.Header.Del(h)
	}
	for name := range res.Header {
		if strings.HasPrefix(name, svcauth.HeaderPrefix) {
			res.Header.Del(name)
		}
	}
	return nil
}

func (g *Gateway) proxyError(service string) func(http.ResponseWriter, *http.Request, error) {
	return func(w http.ResponseWriter, r *http.Request, err error) {
		if errors.Is(r.Context().Err(), context.Canceled) {
			// Клиент закрыл соединение — отвечать некому.
			slog.InfoContext(r.Context(), "client closed request",
				"request_id", httpx.RequestID(r.Context()), "service", service)
			return
		}
		slog.WarnContext(r.Context(), "upstream unavailable",
			"request_id", httpx.RequestID(r.Context()), "service", service, "error", err.Error())
		httpx.WriteError(w, r, apperr.ServiceUnavailable(err))
	}
}

type readyBody struct {
	Status     string            `json:"status"`
	Components map[string]string `json:"components"`
}

// readyz опрашивает /readyz всех микросервисов параллельно. Готов, только если готовы все.
// components.postgres и components.calculation сохраняют смысл прежнего /readyz монолита:
// postgres — у всех сервисов с БД, calculation — информационно, по данным projection.
func (g *Gateway) readyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), readyTimeout)
	defer cancel()
	results := make(map[string]*readyBody, len(g.order))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, name := range g.order {
		up := g.upstreams[name]
		wg.Add(1)
		go func() {
			defer wg.Done()
			body := g.probe(ctx, up)
			mu.Lock()
			results[up.name] = body
			mu.Unlock()
		}()
	}
	wg.Wait()

	components := map[string]string{"postgres": "up", "calculation": "down"}
	status, code := "ready", http.StatusOK
	for _, name := range g.order {
		b := results[name]
		state := "up"
		if b == nil || b.Status != "ready" {
			state = "down"
			status, code = "not_ready", http.StatusServiceUnavailable
		}
		components[name+"-service"] = state
		if b == nil || b.Components["postgres"] != "up" {
			components["postgres"] = "down"
		}
		if name == config.ServiceProjection && b != nil && b.Components["calculation"] == "up" {
			components["calculation"] = "up"
		}
	}
	httpx.WriteJSON(w, code, map[string]any{"status": status, "components": components})
}

func (g *Gateway) probe(ctx context.Context, up *upstream) *readyBody {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, up.url.String()+"/readyz", nil)
	if err != nil {
		return nil
	}
	resp, err := g.client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	var b readyBody
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<10)).Decode(&b); err != nil {
		return nil
	}
	if resp.StatusCode != http.StatusOK {
		b.Status = "not_ready"
	}
	return &b
}
