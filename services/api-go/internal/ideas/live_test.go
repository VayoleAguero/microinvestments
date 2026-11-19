//go:build live

package ideas

import (
	"context"
	"testing"
	"time"

	"microinvest/api/internal/config"
	"microinvest/api/internal/market"
	"microinvest/api/internal/money"
)

// Ручная проверка на живых данных MOEX ISS (нужен интернет):
//
//	go test -tags live -run TestLivePurchase -v ./internal/ideas/
func TestLivePurchase(t *testing.T) {
	m := mustMarket(t)
	c := market.NewClient(config.DefaultMarketDataURL, m.FundTickers())
	snap, err := c.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("quotes=%d bonds=%d index=%d", len(snap.Quotes), len(snap.Bonds), len(snap.Index))
	for _, tc := range []struct {
		amount money.Kopecks
		months int
		risk   Risk
	}{{5_000_00, 6, Balanced}, {35_000_00, 24, Balanced}, {250_000_00, 60, Balanced}, {1_000_000_00, 120, Aggressive}} {
		amount := tc.amount
		p := m.Purchase(snap, amount, tc.months, tc.risk, time.Now())
		t.Logf("=== %s ₽, %d мес, %s: вложено %s, остаток %s", amount, tc.months, tc.risk, p.Invested, p.CashLeft)
		for _, o := range p.Orders {
			t.Logf("  %-12s %-6s %-14s %-32s %4d лот × %10s = %10s %s", o.Class, o.Kind, o.SecID, o.Name, o.Lots, o.LotPrice, o.Cost, o.Maturity)
		}
		for _, c := range p.Classes {
			t.Logf("  итог %-12s план %3d%% %10s факт %10s", c.Class, c.TargetPercent, c.Target, c.Actual)
		}
		for _, n := range p.Notes {
			t.Logf("  ! %s", n)
		}
		if p.Invested+p.CashLeft != amount {
			t.Fatalf("invested %s + left %s != %s", p.Invested, p.CashLeft, amount)
		}
	}
}
