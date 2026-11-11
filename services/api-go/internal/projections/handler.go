package projections

import (
	"net/http"

	"github.com/google/uuid"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/calculation"
	"microinvest/api/internal/httpx"
)

// Handler — POST /api/v1/projections.
type Handler struct {
	svc *Service
}

// NewHandler создаёт обработчик.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

type projectionRequest struct {
	InitialAmount        *string `json:"initial_amount"`
	PeriodicContribution *string `json:"periodic_contribution"`
	Months               *int    `json:"months"`
	AnnualRatePercent    *string `json:"annual_rate_percent"`
	GoalID               *string `json:"goal_id"`
}

type pointResponse struct {
	Month            int    `json:"month"`
	TotalContributed string `json:"total_contributed"`
	EstimatedValue   string `json:"estimated_value"`
}

type projectionResponse struct {
	InitialAmount        string          `json:"initial_amount"`
	PeriodicContribution string          `json:"periodic_contribution"`
	Months               int             `json:"months"`
	AnnualRatePercent    string          `json:"annual_rate_percent"`
	TotalContributed     string          `json:"total_contributed"`
	EstimatedFinalValue  string          `json:"estimated_final_value"`
	Points               []pointResponse `json:"points"`
	Disclaimer           string          `json:"disclaimer"`
}

// Create — POST /api/v1/projections.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	uid, err := httpx.AuthUserID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req projectionRequest
	if err := httpx.DecodeStrict(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	in, err := req.validate()
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	f, err := h.svc.Project(r.Context(), uid, in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toResponse(f))
}

func (req projectionRequest) validate() (Input, error) {
	switch {
	case req.InitialAmount == nil:
		return Input{}, apperr.ValidationMsg("initial_amount", "Укажите стартовую сумму")
	case req.PeriodicContribution == nil:
		return Input{}, apperr.ValidationMsg("periodic_contribution", "Укажите ежемесячный взнос")
	case req.Months == nil:
		return Input{}, apperr.ValidationMsg("months", "Укажите срок в месяцах")
	case req.AnnualRatePercent == nil:
		return Input{}, apperr.ValidationMsg("annual_rate_percent", "Укажите условную ставку")
	}
	in := Input{
		InitialAmount:        *req.InitialAmount,
		PeriodicContribution: *req.PeriodicContribution,
		Months:               *req.Months,
		AnnualRatePercent:    *req.AnnualRatePercent,
	}
	if req.GoalID != nil {
		id, err := uuid.Parse(*req.GoalID)
		if err != nil || len(*req.GoalID) != 36 {
			return Input{}, apperr.Validation("goal_id")
		}
		in.GoalID = &id
	}
	return in, nil
}

func toResponse(f calculation.Forecast) projectionResponse {
	points := make([]pointResponse, 0, len(f.Points))
	for _, p := range f.Points {
		points = append(points, pointResponse{
			Month:            p.Month,
			TotalContributed: p.TotalContributed.String(),
			EstimatedValue:   p.EstimatedValue.String(),
		})
	}
	return projectionResponse{
		InitialAmount:        f.Input.InitialAmount.String(),
		PeriodicContribution: f.Input.PeriodicContribution.String(),
		Months:               f.Input.Months,
		AnnualRatePercent:    f.Input.AnnualRate.String(),
		TotalContributed:     f.TotalContributed.String(),
		EstimatedFinalValue:  f.EstimatedFinalValue.String(),
		Points:               points,
		Disclaimer:           Disclaimer,
	}
}
