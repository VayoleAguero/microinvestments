package ideas

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"microinvest/api/internal/httpx"
	"microinvest/api/internal/market"
	"microinvest/api/internal/money"
	"microinvest/api/internal/portfolios"
)

var testNow = time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)

// testSnapshot — синтетический снимок биржи: по 2+ фонда в классе, 6 бумаг индекса, 5 ОФЗ.
func testSnapshot() *market.Snapshot {
	q := func(id string, priceMicro, val int64, lot int64) market.Quote {
		return market.Quote{SecID: id, Name: "Бумага " + id, LotSize: lot, Price: market.Micro(priceMicro), ValToday: market.Micro(val)}
	}
	quotes := map[string]market.Quote{}
	for _, x := range []market.Quote{
		q("LQDT", 2_137_000, 700e6, 1), q("AKMM", 181_840_000, 1500e6, 1), q("SBMM", 19_880_000, 500e6, 1),
		q("SBGB", 15_499_000, 3e6, 1), q("TOFZ", 14_000_000, 1e3, 1),
		q("SBRB", 19_276_000, 26e6, 1), q("OBLG", 215_360_000, 5e6, 1),
		q("EQMX", 135_400_000, 116e6, 1), q("TMOS", 6_190_000, 1e5, 1),
		q("GOLD", 2_555_500, 23e6, 1), q("SBGD", 29_245_000, 47e6, 1),
		q("LKOH", 5_946_000_000, 5e8, 1), q("SBER", 296_200_000, 1e9, 1), q("T", 3_000_000_000, 2e8, 1),
		q("YDEX", 3_393_500_000, 3e8, 1), q("GMKN", 115_040_000, 2e8, 10), q("ZZZZ", 50_000_000, 1e6, 1),
	} {
		quotes[x.SecID] = x
	}
	w := func(id string, pct int64) market.Weight {
		return market.Weight{SecID: id, Name: id, Percent: market.Micro(pct * 100_000)}
	}
	bond := func(id string, months int, pricePct int64) market.Bond {
		return market.Bond{SecID: id, Name: "ОФЗ " + id, LotSize: 1, FaceValue: 1_000_000_000,
			PricePercent: market.Micro(pricePct * 1_000_000), Accrued: 10_000_000, YieldPct: 15_000_000,
			Maturity: testNow.AddDate(0, months, 0)}
	}
	return &market.Snapshot{
		Quotes: quotes,
		// T и SBER — один сектор «Финансы»: второй должен быть пропущен.
		Index:     []market.Weight{w("LKOH", 141), w("SBER", 132), w("T", 50), w("YDEX", 45), w("GMKN", 40), w("ZZZZ", 10)},
		Bonds:     []market.Bond{bond("SU1", 2, 99), bond("SU2", 10, 97), bond("SU3", 20, 95), bond("SU4", 40, 90), bond("SU5", 120, 70)},
		FetchedAt: testNow,
	}
}

func TestPurchaseInvariants(t *testing.T) {
	m := mustMarket(t)
	snap := testSnapshot()
	for _, amount := range []money.Kopecks{1, 99, 5_000_00, 19_999_99, 35_000_00, 250_000_00, 1_000_000_00, 7_777_777_77} {
		for _, months := range []int{3, 11, 24, 60, 120} {
			for _, risk := range []Risk{Conservative, Balanced, Aggressive} {
				p := m.Purchase(snap, amount, months, risk, testNow)
				if p.Invested+p.CashLeft != amount || p.CashLeft < 0 {
					t.Fatalf("%s/%d/%s: invested %s + left %s", amount, months, risk, p.Invested, p.CashLeft)
				}
				// Остаток не больше цены самого дешёвого пая денежного рынка (LQDT ≈ 2,14 ₽) + копейка округления.
				if p.CashLeft > 215 {
					t.Fatalf("%s/%d/%s: cash left %s", amount, months, risk, p.CashLeft)
				}
				sectorsSeen := map[string]bool{}
				var classSum money.Kopecks
				for _, o := range p.Orders {
					if o.Cost <= 0 {
						t.Fatalf("empty order %+v", o)
					}
					if o.Kind != "deposit" && o.Cost != money.Kopecks(market.RoundMicroToKopecks(o.lotMicro*o.Lots)) {
						t.Fatalf("cost mismatch %+v", o)
					}
					if months < 12 && (o.Class == "stocks" || o.Class == "gold") {
						t.Fatalf("short horizon has %s", o.Class)
					}
					if o.Kind == "share" {
						if sectorsSeen[o.Sector] {
							t.Fatalf("two shares of sector %s", o.Sector)
						}
						sectorsSeen[o.Sector] = true
					}
					if o.Kind == "bond" {
						mat, _ := time.Parse("2006-01-02", o.Maturity)
						if !mat.After(testNow.Add(minOFZMaturity)) {
							t.Fatalf("bond matures too soon: %+v", o)
						}
					}
				}
				for _, c := range p.Classes {
					classSum += c.Actual
				}
				if classSum != p.Invested {
					t.Fatalf("class totals %s != invested %s", classSum, p.Invested)
				}
			}
		}
	}
}

func TestPurchaseDiversifiesLargeAmount(t *testing.T) {
	m := mustMarket(t)
	p := m.Purchase(testSnapshot(), 1_000_000_00, 60, Balanced, testNow)
	count := map[string]int{}
	var shares []string
	for _, o := range p.Orders {
		count[o.Class+"/"+o.Kind]++
		if o.Kind == "share" {
			shares = append(shares, o.SecID)
		}
	}
	if count["money_market/fund"] < 2 || count["corp_bonds/fund"] != 2 || count["gold/fund"] != 2 {
		t.Fatalf("funds must be split between two managers: %v", count)
	}
	if count["ofz/bond"] != MaxLadder {
		t.Fatalf("OFZ ladder: %v", count)
	}
	if count["stocks/fund"] != 1 || len(shares) < 3 {
		t.Fatalf("stocks: index fund + sector leaders expected: %v %v", count, shares)
	}
	for _, s := range shares {
		if s == "T" {
			t.Fatal("second financial share picked")
		}
	}
	for _, c := range p.Classes {
		if diff := int64(c.Actual - c.Target); diff > 6_000_00 || diff < -6_000_00 {
			t.Fatalf("class %s: target %s actual %s", c.Class, c.Target, c.Actual)
		}
	}
}

func TestPurchaseSmallAmountUsesFunds(t *testing.T) {
	m := mustMarket(t)
	p := m.Purchase(testSnapshot(), 3_000_00, 24, Balanced, testNow)
	for _, o := range p.Orders {
		if o.Kind == "share" || o.Kind == "bond" {
			t.Fatalf("small amount must use funds only: %+v", o)
		}
	}
}

func TestPurchaseMissingClassMovesToMoneyMarket(t *testing.T) {
	m := mustMarket(t)
	snap := testSnapshot()
	delete(snap.Quotes, "GOLD")
	delete(snap.Quotes, "SBGD")
	p := m.Purchase(snap, 500_000_00, 120, Balanced, testNow)
	if len(p.Notes) == 0 {
		t.Fatal("expected a note about gold")
	}
	for _, o := range p.Orders {
		if o.Class == "gold" {
			t.Fatalf("gold order without quotes: %+v", o)
		}
	}
	if p.Invested+p.CashLeft != 500_000_00 {
		t.Fatal("amount not preserved")
	}
}

func TestPurchaseZeroAmount(t *testing.T) {
	p := mustMarket(t).Purchase(testSnapshot(), 0, 24, Balanced, testNow)
	if len(p.Orders) != 0 || len(p.Notes) != 1 {
		t.Fatalf("%+v", p)
	}
}

// --- HTTP ---

type fakeSource struct {
	snap *market.Snapshot
	err  error
}

func (f fakeSource) Snapshot(context.Context) (*market.Snapshot, error) { return f.snap, f.err }

type fakePortfolios struct{ total money.Kopecks }

func (f fakePortfolios) List(context.Context, uuid.UUID, int, int) ([]portfolios.Portfolio, error) {
	return []portfolios.Portfolio{{TotalContributed: f.total}}, nil
}

func purchaseCall(t *testing.T, h *PurchaseHandler, user uuid.UUID, query string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, "/api/v1/investment-ideas/purchase"+query, nil)
	r = r.WithContext(httpx.WithUserID(r.Context(), user))
	w := httptest.NewRecorder()
	h.Get(w, r)
	return w
}

func TestPurchaseHandler(t *testing.T) {
	m := mustMarket(t)
	owner, goal := uuid.New(), uuid.New()
	h := NewPurchaseHandler(m, fakeSource{snap: testSnapshot()}, fakeGoals{owner, goal}, fakePortfolios{total: 150_000_00})
	h.now = func() time.Time { return testNow }

	w := purchaseCall(t, h, owner, "?goal_id="+goal.String())
	if w.Code != http.StatusOK {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	for _, want := range []string{`"amount":"150000.00"`, `"amount_source":"portfolio"`, `"horizon_months":24`, `"stale":false`} {
		if !strings.Contains(w.Body.String(), want) {
			t.Fatalf("missing %s in %s", want, w.Body)
		}
	}

	if w := purchaseCall(t, h, owner, "?amount=5000&months=6"); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"amount_source":"query"`) {
		t.Fatalf("amount query: %d %s", w.Code, w.Body)
	}
	for q, status := range map[string]int{
		"?amount=0": 422, "?amount=-5": 422, "?amount=1.234": 422, "?risk=x": 422,
		"?goal_id=" + uuid.NewString(): 404,
	} {
		if w := purchaseCall(t, h, owner, q); w.Code != status {
			t.Errorf("%s → %d, want %d", q, w.Code, status)
		}
	}

	down := NewPurchaseHandler(m, fakeSource{err: errors.New("iss down")}, fakeGoals{}, fakePortfolios{total: 100})
	if w := purchaseCall(t, down, owner, ""); w.Code != http.StatusServiceUnavailable || !strings.Contains(w.Body.String(), "MARKET_DATA_UNAVAILABLE") {
		t.Fatalf("market down: %d %s", w.Code, w.Body)
	}
	off := NewPurchaseHandler(m, nil, fakeGoals{}, fakePortfolios{})
	if w := purchaseCall(t, off, owner, ""); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("market off: %d", w.Code)
	}
}
