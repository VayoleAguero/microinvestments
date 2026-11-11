package httpx

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"microinvest/api/internal/apperr"
)

type sample struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

func decode(t *testing.T, contentType, body string) error {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(body))
	if contentType != "" {
		r.Header.Set("Content-Type", contentType)
	}
	var s sample
	return DecodeStrict(httptest.NewRecorder(), r, &s)
}

func kindOf(err error) apperr.Kind {
	if ae, ok := apperr.As(err); ok {
		return ae.Kind
	}
	return -1
}

func TestDecodeStrict(t *testing.T) {
	cases := []struct {
		name, ct, body string
		kind           apperr.Kind
		field          string
		ok             bool
	}{
		{name: "valid", ct: "application/json", body: `{"name":"a","count":1}`, ok: true},
		{name: "charset ok", ct: "application/json; charset=utf-8", body: `{"name":"a"}`, ok: true},
		{name: "unknown field", ct: "application/json", body: `{"name":"a","user_id":"x"}`, kind: apperr.KindValidation, field: "user_id"},
		{name: "wrong type", ct: "application/json", body: `{"count":"1"}`, kind: apperr.KindValidation, field: "count"},
		{name: "syntax", ct: "application/json", body: `{"name":`, kind: apperr.KindMalformedJSON},
		{name: "trailing data", ct: "application/json", body: `{"name":"a"}{"name":"b"}`, kind: apperr.KindMalformedJSON},
		{name: "array", ct: "application/json", body: `[1]`, kind: apperr.KindValidation, field: "body"},
		{name: "empty", ct: "application/json", body: ``, kind: apperr.KindMalformedJSON},
		{name: "no content type", ct: "", body: `{"name":"a"}`, kind: apperr.KindValidation, field: "Content-Type"},
		{name: "too large", ct: "application/json", body: `{"name":"` + strings.Repeat("a", MaxBodyBytes) + `"}`, kind: apperr.KindPayloadTooLarge},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := decode(t, c.ct, c.body)
			if c.ok {
				if err != nil {
					t.Fatalf("unexpected error %v", err)
				}
				return
			}
			if kindOf(err) != c.kind {
				t.Fatalf("kind = %v, want %v (err %v)", kindOf(err), c.kind, err)
			}
			if c.field != "" {
				ae, _ := apperr.As(err)
				if ae.Field != c.field {
					t.Fatalf("field = %q, want %q", ae.Field, c.field)
				}
			}
		})
	}
}

func TestWriteErrorFormatAndStatus(t *testing.T) {
	cases := map[apperr.Kind]int{
		apperr.KindValidation:             422,
		apperr.KindMalformedJSON:          400,
		apperr.KindUnauthenticated:        401,
		apperr.KindNotFound:               404,
		apperr.KindConflict:               409,
		apperr.KindIdempotencyConflict:    409,
		apperr.KindRateLimited:            429,
		apperr.KindPayloadTooLarge:        413,
		apperr.KindOutOfRange:             422,
		apperr.KindCalculationUnavailable: 503,
		apperr.KindBadGateway:             502,
		apperr.KindInternal:               500,
	}
	for kind, status := range cases {
		rec := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r = r.WithContext(WithRequestID(r.Context(), "00000000-0000-4000-8000-000000000001"))
		WriteError(rec, r, &apperr.Error{Kind: kind, Message: "m", Field: "f", RetryAfterSeconds: 7})
		if rec.Code != status {
			t.Fatalf("kind %v: status %d, want %d", kind, rec.Code, status)
		}
		var body map[string]map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body["error"]["request_id"] != "00000000-0000-4000-8000-000000000001" || body["error"]["code"] == "" {
			t.Fatalf("bad body: %s", rec.Body.String())
		}
		if kind == apperr.KindRateLimited && rec.Header().Get("Retry-After") != "7" {
			t.Fatal("Retry-After missing")
		}
		if kind == apperr.KindUnauthenticated && rec.Header().Get("WWW-Authenticate") == "" {
			t.Fatal("WWW-Authenticate missing")
		}
	}
}

func TestUnknownErrorHidesDetails(t *testing.T) {
	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	WriteError(rec, r, errSecret{})
	if rec.Code != 500 || strings.Contains(rec.Body.String(), "pq: password") {
		t.Fatalf("internal details leaked: %d %s", rec.Code, rec.Body.String())
	}
}

type errSecret struct{}

func (errSecret) Error() string {
	return "pq: password authentication failed for user postgres at /var/lib"
}

func TestRequestIDMiddleware(t *testing.T) {
	var seen string
	h := RequestIDMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { seen = RequestID(r.Context()) }))

	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("X-Request-ID", "11111111-2222-4333-8444-555555555555")
	h.ServeHTTP(rec, r)
	if seen != "11111111-2222-4333-8444-555555555555" || rec.Header().Get("X-Request-ID") != seen {
		t.Fatalf("valid id not propagated: %q", seen)
	}

	rec = httptest.NewRecorder()
	r = httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("X-Request-ID", "bad\nvalue")
	h.ServeHTTP(rec, r)
	if len(seen) != 36 || seen == "bad\nvalue" {
		t.Fatalf("invalid id must be replaced: %q", seen)
	}
}

func TestRecoverMiddleware(t *testing.T) {
	h := RequestIDMiddleware(RecoverMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom /secret/path") })))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != 500 || strings.Contains(rec.Body.String(), "secret") {
		t.Fatalf("panic not handled safely: %d %s", rec.Code, rec.Body.String())
	}
}

func TestPathUUID(t *testing.T) {
	mux := http.NewServeMux()
	var got error
	mux.HandleFunc("GET /goals/{id}", func(w http.ResponseWriter, r *http.Request) { _, got = PathUUID(r, "id") })
	for raw, ok := range map[string]bool{
		"7c9e6679-7425-40de-944b-e07fc1f90ae7":          true,
		"7c9e6679742540de944be07fc1f90ae7":              false,
		"{7c9e6679-7425-40de-944b-e07fc1f90ae7}":        false,
		"not-a-uuid":                                    false,
		"urn:uuid:7c9e6679-7425-40de-944b-e07fc1f90ae7": false,
	} {
		mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/goals/"+raw, nil))
		if (got == nil) != ok {
			t.Fatalf("%q: err=%v, want ok=%v", raw, got, ok)
		}
	}
}
