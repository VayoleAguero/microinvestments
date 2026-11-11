package httpx

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestLoggingMiddlewareFieldsAndNoSecrets(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	uid := uuid.MustParse("7c9e6679-7425-40de-944b-e07fc1f90ae7")
	mux := http.NewServeMux()
	mux.Handle("POST /goals/{id}", RoutePattern(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// имитация auth middleware: новый *Request с user_id в контексте
		r = r.WithContext(WithUserID(r.Context(), uid))
		w.WriteHeader(http.StatusCreated)
	})))
	h := Chain(mux, RequestIDMiddleware, RecoverMiddleware, LoggingMiddleware, SecurityHeaders)

	r := httptest.NewRequest(http.MethodPost, "/goals/11111111-2222-4333-8444-555555555555?token=qsecret",
		strings.NewReader(`{"password":"bodysecret"}`))
	r.Header.Set("Authorization", "Bearer headersecret")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)

	line := buf.String()
	for _, secret := range []string{"headersecret", "bodysecret", "qsecret", "11111111-2222-4333-8444-555555555555"} {
		if strings.Contains(line, secret) {
			t.Fatalf("log leaks %q: %s", secret, line)
		}
	}
	var entry map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(line)), &entry); err != nil {
		t.Fatalf("log is not one JSON line: %v: %s", err, line)
	}
	if entry["route"] != "POST /goals/{id}" || entry["status"] != float64(201) || entry["user_id"] != uid.String() {
		t.Fatalf("unexpected log entry: %v", entry)
	}
	if entry["request_id"] != rec.Header().Get("X-Request-ID") {
		t.Fatalf("request_id mismatch: %v vs %s", entry["request_id"], rec.Header().Get("X-Request-ID"))
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("security headers missing")
	}
}
