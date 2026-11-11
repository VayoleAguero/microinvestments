package httpx

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"microinvest/api/internal/apperr"
)

func TestParsePage(t *testing.T) {
	cases := []struct {
		query         string
		limit, offset int
		badField      string
	}{
		{"", DefaultLimit, 0, ""},
		{"limit=1", 1, 0, ""},
		{"limit=100&offset=40", 100, 40, ""},
		{"offset=0", DefaultLimit, 0, ""},
		{"offset=1000000", DefaultLimit, MaxOffset, ""},
		{"limit=0", 0, 0, "limit"},
		{"limit=101", 0, 0, "limit"},
		{"limit=abc", 0, 0, "limit"},
		{"limit=", 0, 0, "limit"},
		{"limit=-1", 0, 0, "limit"},
		{"limit=+5", 0, 0, "limit"},
		{"limit=5.0", 0, 0, "limit"},
		{"limit=1&limit=2", 0, 0, "limit"},
		{"limit=99999999999999999999", 0, 0, "limit"},
		{"offset=-1", 0, 0, "offset"},
		{"offset=1000001", 0, 0, "offset"},
		{"offset=x", 0, 0, "offset"},
	}
	for _, c := range cases {
		r := httptest.NewRequest(http.MethodGet, "/x?"+c.query, nil)
		p, err := ParsePage(r)
		if c.badField != "" {
			ae, ok := apperr.As(err)
			if !ok || ae.Kind != apperr.KindValidation || ae.Field != c.badField {
				t.Errorf("%q: want 422 on %s, got %v", c.query, c.badField, err)
			}
			continue
		}
		if err != nil || p.Limit != c.limit || p.Offset != c.offset {
			t.Errorf("%q: got %+v, %v; want limit=%d offset=%d", c.query, p, err, c.limit, c.offset)
		}
	}
}

func TestIdempotencyKey(t *testing.T) {
	const valid = "6f1c2a7e-1d1b-4c55-9a51-2b3f4c5d6e7f"
	cases := []struct {
		values []string
		ok     bool
	}{
		{[]string{valid}, true},
		{[]string{"6F1C2A7E-1D1B-4C55-9A51-2B3F4C5D6E7F"}, true},
		{nil, false},
		{[]string{""}, false},
		{[]string{"not-a-uuid"}, false},
		{[]string{"{" + valid + "}"}, false},
		{[]string{"urn:uuid:" + valid}, false},
		{[]string{"6f1c2a7e1d1b4c559a512b3f4c5d6e7f"}, false},
		{[]string{"00000000-0000-0000-0000-000000000000"}, false},
		{[]string{valid, valid}, false},
	}
	for _, c := range cases {
		r := httptest.NewRequest(http.MethodPost, "/x", nil)
		for _, v := range c.values {
			r.Header.Add(HeaderIdempotencyKey, v)
		}
		_, err := IdempotencyKey(r)
		if c.ok != (err == nil) {
			t.Errorf("%q: err = %v", c.values, err)
		}
		if err != nil {
			if ae, ok := apperr.As(err); !ok || ae.Kind != apperr.KindValidation || ae.Field != HeaderIdempotencyKey {
				t.Errorf("%q: want 422 on Idempotency-Key, got %v", c.values, err)
			}
		}
	}
}

func TestNewPageResponse(t *testing.T) {
	page := Page{Limit: 2, Offset: 4}
	r := NewPageResponse(page, []int{1, 2, 3})
	if len(r.Items) != 2 || !r.HasMore || r.Limit != 2 || r.Offset != 4 {
		t.Fatalf("unexpected %+v", r)
	}
	r = NewPageResponse(page, []int{1, 2})
	if len(r.Items) != 2 || r.HasMore {
		t.Fatalf("unexpected %+v", r)
	}
	empty := NewPageResponse[int](page, nil)
	buf, err := json.Marshal(empty)
	if err != nil {
		t.Fatal(err)
	}
	if string(buf) != `{"items":[],"limit":2,"offset":4,"has_more":false}` {
		t.Fatalf("empty page JSON = %s", buf)
	}
}
