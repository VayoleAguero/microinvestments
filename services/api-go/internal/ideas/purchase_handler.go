package ideas

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/goals"
	"microinvest/api/internal/httpx"
	"microinvest/api/internal/market"
	"microinvest/api/internal/money"
	"microinvest/api/internal/portfolios"
	"microinvest/api/internal/repository"
)

// MarketSource — снимок биржевых данных (market.Client).
type MarketSource interface {
	Snapshot(ctx context.Context) (*market.Snapshot, error)
}

// PortfolioStore — портфели владельца (portfolios.Repository).
type PortfolioStore interface {
	List(ctx context.Context, userID uuid.UUID, limit, offset int) ([]portfolios.Portfolio, error)
}

// MarketSourceName — подпись источника в ответе.
const (
	MarketSourceName = "Московская биржа, MOEX ISS (открытые данные, задержка до 15 минут)"
	MarketSourceURL  = "https://iss.moex.com/iss/reference/"
)

// PurchaseHandler — GET /api/v1/investment-ideas/purchase.
type PurchaseHandler struct {
	market     *Market
	source     MarketSource // nil — биржевые данные отключены (MARKET_DATA_URL=off)
	goals      GoalStore
	portfolios PortfolioStore
	now        func() time.Time
}

// NewPurchaseHandler создаёт обработчик.
func NewPurchaseHandler(m *Market, source MarketSource, g GoalStore, p PortfolioStore) *PurchaseHandler {
	return &PurchaseHandler{market: m, source: source, goals: g, portfolios: p, now: time.Now}
}

type orderResponse struct {
	Class      string  `json:"class"`
	ClassTitle string  `json:"class_title"`
	Kind       string  `json:"kind"`
	SecID      *string `json:"secid"`
	Name       string  `json:"name"`
	Lots       int64   `json:"lots"`
	LotSize    int64   `json:"lot_size"`
	LotPrice   *string `json:"lot_price"`
	Cost       string  `json:"cost"`
	YieldPct   *string `json:"yield_percent"`
	Maturity   *string `json:"maturity_date"`
	Sector     *string `json:"sector"`
	Reason     string  `json:"reason"`
}

type classResponse struct {
	Class         string `json:"class"`
	Title         string `json:"title"`
	TargetPercent int    `json:"target_percent"`
	Target        string `json:"target_amount"`
	Actual        string `json:"actual_amount"`
}

type purchaseResponse struct {
	Amount              string          `json:"amount"`
	AmountSource        string          `json:"amount_source"`
	Goal                *goalRef        `json:"goal"`
	RiskProfile         Risk            `json:"risk_profile"`
	HorizonMonths       int             `json:"horizon_months"`
	HorizonLabel        string          `json:"horizon_label"`
	ExpectedRatePercent string          `json:"expected_annual_rate_percent"`
	Orders              []orderResponse `json:"orders"`
	Classes             []classResponse `json:"classes"`
	Invested            string          `json:"invested"`
	CashLeft            string          `json:"cash_left"`
	Notes               []string        `json:"notes"`
	Source              sourceResponse  `json:"source"`
	Disclaimer          string          `json:"disclaimer"`
}

type sourceResponse struct {
	Name      string `json:"name"`
	URL       string `json:"url"`
	FetchedAt string `json:"fetched_at"`
	Stale     bool   `json:"stale"`
}

// PurchaseDisclaimer — предупреждение подбора.
const PurchaseDisclaimer = "Учебный подбор по открытым данным биржи, а не индивидуальная инвестиционная рекомендация. " +
	"В приложении покупки не совершаются: взносы виртуальные. Цены меняются, комиссии брокера и налоги не учтены."

// Get — GET /api/v1/investment-ideas/purchase?goal_id=&months=&risk=&amount=.
// Сумма: amount (до 1 000 000 000.00) или текущие виртуальные накопления пользователя.
func (h *PurchaseHandler) Get(w http.ResponseWriter, r *http.Request) {
	uid, err := httpx.AuthUserID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	q := r.URL.Query()
	risk, ok := ParseRisk(q.Get("risk"))
	if !ok {
		httpx.WriteError(w, r, apperr.ValidationMsg("risk", "Профиль: conservative, balanced или aggressive"))
		return
	}
	months := DefaultMonths
	var ref *goalRef
	if raw := q.Get("goal_id"); raw != "" {
		id, perr := uuid.Parse(raw)
		if perr != nil || len(raw) != 36 {
			httpx.WriteError(w, r, apperr.Validation("goal_id"))
			return
		}
		g, gerr := h.goals.Get(r.Context(), uid, id)
		if gerr != nil {
			if errors.Is(gerr, repository.ErrNotFound) {
				httpx.WriteError(w, r, apperr.NotFound())
				return
			}
			httpx.WriteError(w, r, apperr.Internal(gerr))
			return
		}
		months = g.PeriodMonths
		ref = &goalRef{ID: g.ID.String(), Title: g.Title}
	} else if raw := q.Get("months"); raw != "" {
		n, perr := strconv.Atoi(raw)
		if perr != nil || n < goals.MinPeriodMonths || n > goals.MaxPeriodMonths || raw != strconv.Itoa(n) {
			httpx.WriteError(w, r, apperr.ValidationMsg("months", "Срок — от 1 до 600 месяцев"))
			return
		}
		months = n
	}

	var amount money.Kopecks
	source := "portfolio"
	if raw := q.Get("amount"); raw != "" {
		a, perr := money.Parse(raw)
		if perr != nil || !a.InRange(1, money.MaxGoalTarget) {
			httpx.WriteError(w, r, apperr.ValidationMsg("amount", "Сумма — от 0.01 до 1000000000.00"))
			return
		}
		amount, source = a, "query"
	} else {
		list, lerr := h.portfolios.List(r.Context(), uid, 100, 0)
		if lerr != nil {
			httpx.WriteError(w, r, apperr.Internal(lerr))
			return
		}
		for _, p := range list {
			if amount, lerr = money.Add(amount, p.TotalContributed); lerr != nil {
				httpx.WriteError(w, r, apperr.Internal(lerr))
				return
			}
		}
	}

	if h.source == nil {
		httpx.WriteError(w, r, apperr.MarketUnavailable(errors.New("market data disabled")))
		return
	}
	snap, err := h.source.Snapshot(r.Context())
	if err != nil {
		httpx.WriteError(w, r, apperr.MarketUnavailable(err))
		return
	}
	p := h.market.Purchase(snap, amount, months, risk, h.now())
	httpx.WriteJSON(w, http.StatusOK, toPurchaseResponse(p, source, ref))
}

func optStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func toPurchaseResponse(p Purchase, source string, ref *goalRef) purchaseResponse {
	orders := make([]orderResponse, 0, len(p.Orders))
	for _, o := range p.Orders {
		or := orderResponse{
			Class: o.Class, ClassTitle: o.ClassTitle, Kind: o.Kind, SecID: optStr(o.SecID), Name: o.Name,
			Lots: o.Lots, LotSize: o.LotSize, Cost: o.Cost.String(), YieldPct: optStr(o.Yield),
			Maturity: optStr(o.Maturity), Sector: optStr(o.Sector), Reason: o.Reason,
		}
		if o.Kind != "deposit" {
			lp := o.LotPrice.String()
			or.LotPrice = &lp
		}
		orders = append(orders, or)
	}
	classes := make([]classResponse, 0, len(p.Classes))
	for _, c := range p.Classes {
		classes = append(classes, classResponse{Class: c.Class, Title: c.Title, TargetPercent: c.TargetPercent,
			Target: c.Target.String(), Actual: c.Actual.String()})
	}
	notes := p.Notes
	if notes == nil {
		notes = []string{}
	}
	fetched := ""
	if !p.FetchedAt.IsZero() {
		fetched = httpx.Timestamp(p.FetchedAt)
	}
	return purchaseResponse{
		Amount: p.Amount.String(), AmountSource: source, Goal: ref, RiskProfile: p.Plan.Risk,
		HorizonMonths: p.Plan.HorizonMonths, HorizonLabel: p.Plan.HorizonLabel,
		ExpectedRatePercent: p.Plan.ExpectedRatePercent, Orders: orders, Classes: classes,
		Invested: p.Invested.String(), CashLeft: p.CashLeft.String(), Notes: notes,
		Source:     sourceResponse{Name: MarketSourceName, URL: MarketSourceURL, FetchedAt: fetched, Stale: p.Stale},
		Disclaimer: PurchaseDisclaimer,
	}
}
