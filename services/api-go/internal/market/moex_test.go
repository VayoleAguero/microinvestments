package market

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Ответы ISS в формате iss.meta=off (сокращённые реальные данные 2026-11-19).
const (
	issIndex = `{"analytics":{"columns":["indexid","tradedate","ticker","shortnames","secids","weight","tradingsession","trade_session_date"],
"data":[["IMOEX","2026-11-18","SBER","Сбербанк","SBER",13.2,3,"2026-11-18"],["IMOEX","2026-11-18","LKOH","ЛУКОЙЛ","LKOH",14.1,3,"2026-11-18"],["IMOEX","2026-11-18","ROSN","Роснефть","ROSN",4.9,3,"2026-11-18"]]}}`
	issShares = `{"securities":{"columns":["SECID","SECNAME","SHORTNAME","LOTSIZE","PREVPRICE","CURRENCYID"],
"data":[["LQDT","БПИФ Ликвидность УК ВИМ","LQDT ETF",1,2.1362,"SUR"],["SBER","Сбербанк России ПАО ао","Сбербанк",1,297.91,"SUR"],["LKOH","НК ЛУКОЙЛ (ПАО) - ао","ЛУКОЙЛ",1,5950,"SUR"],["USDX","Фонд в долларах","USDX",1,10,"USD"]]},
"marketdata":{"columns":["SECID","LAST","VALTODAY"],"data":[["LQDT",2.137,764165574],["SBER",null,1070070312],["LKOH",5946,500000000],["USDX",10,1]]}}`
	issBonds = `{"securities":{"columns":["SECID","SHORTNAME","LOTSIZE","FACEVALUE","FACEUNIT","PREVPRICE","ACCRUEDINT","MATDATE","COUPONPERCENT"],
"data":[["SU26207RMFS9","ОФЗ 26207",1,1000,"SUR",98.929,23.89,"2027-02-03",8.15],["RU000A10DQA8","ОФЗ 33 CNY",1,10000,"CNY",96.674,3845.10504,"2033-06-01",7.0],["SU52005RMFS4","ОФЗ-ИН",1,1000,"SUR",95,1,"2033-05-17",2.5]]},
"marketdata":{"columns":["SECID","LAST","YIELD"],"data":[["SU26207RMFS9",98.927,13.91],["RU000A10DQA8",null,7.8],["SU52005RMFS4",95,5]]}}`
)

func fakeISS(t *testing.T, calls *atomic.Int32, fail *atomic.Bool) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if fail.Load() {
			http.Error(w, "down", http.StatusBadGateway)
			return
		}
		if r.URL.Query().Get("iss.meta") != "off" {
			t.Errorf("iss.meta not off: %s", r.URL)
		}
		switch {
		case strings.HasSuffix(r.URL.Path, "/analytics/IMOEX.json"):
			_, _ = w.Write([]byte(issIndex))
		case strings.Contains(r.URL.Path, "/boards/TQBR/"):
			if !strings.Contains(r.URL.Query().Get("securities"), "LQDT") {
				t.Errorf("fund tickers not requested: %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(issShares))
		case strings.Contains(r.URL.Path, "/boards/TQOB/"):
			_, _ = w.Write([]byte(issBonds))
		default:
			http.NotFound(w, r)
		}
	}))
}

func TestSnapshotParsesISS(t *testing.T) {
	var calls atomic.Int32
	var fail atomic.Bool
	srv := fakeISS(t, &calls, &fail)
	defer srv.Close()
	c := NewClient(srv.URL, []string{"LQDT"})
	s, err := c.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if s.Index[0].SecID != "LKOH" || s.Index[0].Percent != 14_100_000 {
		t.Fatalf("index not sorted by weight: %+v", s.Index)
	}
	lq := s.Quotes["LQDT"]
	if lq.Price != 2_137_000 || lq.LotPriceKopecks() != 214 || lq.ValToday != 764_165_574_000_000 {
		t.Fatalf("LQDT: %+v", lq)
	}
	if s.Quotes["SBER"].Price != 297_910_000 { // LAST = null → PREVPRICE
		t.Fatalf("SBER: %+v", s.Quotes["SBER"])
	}
	if _, ok := s.Quotes["USDX"]; ok {
		t.Fatal("non-rouble fund must be skipped")
	}
	if len(s.Bonds) != 1 || s.Bonds[0].SecID != "SU26207RMFS9" {
		t.Fatalf("only rouble OFZ-PD expected: %+v", s.Bonds)
	}
	// 1000 × 98.927 % + НКД 23.89 = 1013.16 ₽.
	if got := s.Bonds[0].LotPriceKopecks(); got != 101_316 {
		t.Fatalf("bond lot = %d", got)
	}
}

func TestSnapshotCacheAndStaleFallback(t *testing.T) {
	var calls atomic.Int32
	var fail atomic.Bool
	srv := fakeISS(t, &calls, &fail)
	defer srv.Close()
	now := time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)
	c := NewClient(srv.URL, []string{"LQDT"})
	c.SetClock(func() time.Time { return now })

	if _, err := c.Snapshot(context.Background()); err != nil {
		t.Fatal(err)
	}
	first := calls.Load()
	if _, err := c.Snapshot(context.Background()); err != nil || calls.Load() != first {
		t.Fatalf("within TTL must be cached: calls %d → %d", first, calls.Load())
	}

	fail.Store(true)
	now = now.Add(TTL + time.Second)
	s, err := c.Snapshot(context.Background())
	if err != nil || !s.Stale {
		t.Fatalf("expected stale snapshot, got %v %v", s, err)
	}

	now = now.Add(MaxStale)
	if _, err := c.Snapshot(context.Background()); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("expected ErrUnavailable, got %v", err)
	}
}

func TestMicro(t *testing.T) {
	cases := map[string]Micro{
		"2.137": 2_137_000, "3845.10504": 3_845_105_040, "10000": 10_000_000_000, "null": 0,
		"7.0000000000": 7_000_000, "1.23456789": 1_234_568, "-1.5": -1_500_000, "1e5": 0, `"x"`: 0,
	}
	for in, want := range cases {
		if got := micro(json.RawMessage(in)); got != want {
			t.Errorf("micro(%s) = %d, want %d", in, got, want)
		}
	}
}
