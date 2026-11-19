package ideas

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/google/uuid"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/goals"
	"microinvest/api/internal/httpx"
	"microinvest/api/internal/money"
	"microinvest/api/internal/repository"
)

// DefaultMonths — срок плана, если не передана цель и не указан months.
const DefaultMonths = 36

// GoalStore — чтение цели владельца (goals.Repository).
type GoalStore interface {
	Get(ctx context.Context, userID, id uuid.UUID) (goals.Goal, error)
}

// Handler — GET /api/v1/investment-ideas.
type Handler struct {
	market *Market
	goals  GoalStore
}

// NewHandler создаёт обработчик.
func NewHandler(market *Market, goals GoalStore) *Handler {
	return &Handler{market: market, goals: goals}
}

type instrumentResponse struct {
	Code                string   `json:"code"`
	Title               string   `json:"title"`
	SharePercent        int      `json:"share_percent"`
	MonthlyAmount       *string  `json:"monthly_amount"`
	ExpectedRatePercent string   `json:"expected_rate_percent"`
	RateRange           string   `json:"rate_range"`
	RiskLevel           string   `json:"risk_level"`
	Liquidity           string   `json:"liquidity"`
	Why                 string   `json:"why"`
	HowToBuy            []string `json:"how_to_buy"`
}

type goalRef struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type marketResponse struct {
	AsOf           string   `json:"as_of"`
	KeyRatePercent string   `json:"key_rate_percent"`
	Summary        string   `json:"summary"`
	Sources        []Source `json:"sources"`
}

type ideasResponse struct {
	Goal                *goalRef             `json:"goal"`
	RiskProfile         Risk                 `json:"risk_profile"`
	HorizonMonths       int                  `json:"horizon_months"`
	Horizon             Horizon              `json:"horizon"`
	HorizonLabel        string               `json:"horizon_label"`
	HorizonNote         string               `json:"horizon_note"`
	MonthlyContribution *string              `json:"monthly_contribution"`
	ExpectedRatePercent string               `json:"expected_annual_rate_percent"`
	Allocations         []instrumentResponse `json:"allocations"`
	Steps               []string             `json:"steps"`
	Warnings            []string             `json:"warnings"`
	Market              marketResponse       `json:"market"`
	LearnCourseSlug     string               `json:"learn_course_slug"`
	Disclaimer          string               `json:"disclaimer"`
}

// LearnCourseSlug — курс, который объясняет инструменты плана (E8).
const LearnCourseSlug = "investing-practice"

// Get — GET /api/v1/investment-ideas?goal_id=&months=&risk=.
// goal_id (своя цель) задаёт срок и взнос; чужая или несуществующая цель → 404.
// Без цели срок берётся из months (1–600, по умолчанию 36), взнос не делится.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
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
	var monthly *money.Kopecks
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
		c := g.ContributionAmount
		monthly = &c
		ref = &goalRef{ID: g.ID.String(), Title: g.Title}
	} else if raw := q.Get("months"); raw != "" {
		n, perr := strconv.Atoi(raw)
		if perr != nil || n < goals.MinPeriodMonths || n > goals.MaxPeriodMonths || raw != strconv.Itoa(n) {
			httpx.WriteError(w, r, apperr.ValidationMsg("months", "Срок — от 1 до 600 месяцев"))
			return
		}
		months = n
	}

	p := h.market.Build(months, risk, monthly)
	httpx.WriteJSON(w, http.StatusOK, h.toResponse(p, ref))
}

func (h *Handler) toResponse(p Plan, ref *goalRef) ideasResponse {
	allocs := make([]instrumentResponse, 0, len(p.Allocations))
	for _, a := range p.Allocations {
		var amount *string
		if a.MonthlyAmount != nil {
			s := a.MonthlyAmount.String()
			amount = &s
		}
		in := a.Instrument
		allocs = append(allocs, instrumentResponse{
			Code:                in.Code,
			Title:               in.Title,
			SharePercent:        a.SharePercent,
			MonthlyAmount:       amount,
			ExpectedRatePercent: in.ExpectedRatePercent,
			RateRange:           in.RateRange,
			RiskLevel:           in.RiskLevel,
			Liquidity:           in.Liquidity,
			Why:                 in.Why,
			HowToBuy:            in.HowToBuy,
		})
	}
	var monthly *string
	if p.MonthlyContribution != nil {
		s := p.MonthlyContribution.String()
		monthly = &s
	}
	return ideasResponse{
		Goal:                ref,
		RiskProfile:         p.Risk,
		HorizonMonths:       p.HorizonMonths,
		Horizon:             p.Horizon,
		HorizonLabel:        p.HorizonLabel,
		HorizonNote:         p.HorizonNote,
		MonthlyContribution: monthly,
		ExpectedRatePercent: p.ExpectedRatePercent,
		Allocations:         allocs,
		Steps:               Steps,
		Warnings:            Warnings,
		Market: marketResponse{
			AsOf:           h.market.AsOf,
			KeyRatePercent: h.market.KeyRatePercent,
			Summary:        h.market.Summary,
			Sources:        h.market.Sources,
		},
		LearnCourseSlug: LearnCourseSlug,
		Disclaimer:      Disclaimer,
	}
}
