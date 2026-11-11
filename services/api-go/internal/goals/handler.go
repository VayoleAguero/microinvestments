package goals

import (
	"net/http"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/httpx"
)

// Handler — HTTP-обработчики /api/v1/goals.
type Handler struct {
	svc *Service
}

// NewHandler создаёт обработчик.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// createRequest: указатели — чтобы отличить отсутствующее поле; деньги — только строки
// (JSON number даёт ошибку типа → 422 с именем поля).
type createRequest struct {
	Title              *string `json:"title"`
	TargetAmount       *string `json:"target_amount"`
	ContributionAmount *string `json:"contribution_amount"`
	PeriodMonths       *int    `json:"period_months"`
}

// patchRequest: Optional различает «поле не передано» и «передан null» (null запрещён).
type patchRequest struct {
	Title              httpx.Optional `json:"title"`
	TargetAmount       httpx.Optional `json:"target_amount"`
	ContributionAmount httpx.Optional `json:"contribution_amount"`
	PeriodMonths       httpx.Optional `json:"period_months"`
}

type goalResponse struct {
	ID                 string `json:"id"`
	UserID             string `json:"user_id"`
	Title              string `json:"title"`
	TargetAmount       string `json:"target_amount"`
	ContributionAmount string `json:"contribution_amount"`
	PeriodMonths       int    `json:"period_months"`
	CreatedAt          string `json:"created_at"`
	UpdatedAt          string `json:"updated_at"`
}

func toResponse(g Goal) goalResponse {
	return goalResponse{
		ID:                 g.ID.String(),
		UserID:             g.UserID.String(),
		Title:              g.Title,
		TargetAmount:       g.TargetAmount.String(),
		ContributionAmount: g.ContributionAmount.String(),
		PeriodMonths:       g.PeriodMonths,
		CreatedAt:          httpx.Timestamp(g.CreatedAt),
		UpdatedAt:          httpx.Timestamp(g.UpdatedAt),
	}
}

// Create — POST /api/v1/goals.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	uid, err := httpx.AuthUserID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req createRequest
	if err := httpx.DecodeStrict(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	in, err := req.validate()
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	g, err := h.svc.Create(r.Context(), uid, in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, toResponse(g))
}

func (req createRequest) validate() (CreateInput, error) {
	switch {
	case req.Title == nil:
		return CreateInput{}, apperr.ValidationMsg("title", "Укажите название цели")
	case req.TargetAmount == nil:
		return CreateInput{}, apperr.ValidationMsg("target_amount", "Укажите целевую сумму")
	case req.ContributionAmount == nil:
		return CreateInput{}, apperr.ValidationMsg("contribution_amount", "Укажите ежемесячный взнос")
	case req.PeriodMonths == nil:
		return CreateInput{}, apperr.ValidationMsg("period_months", "Укажите срок в месяцах")
	}
	return CreateInput{
		Title:              *req.Title,
		TargetAmount:       *req.TargetAmount,
		ContributionAmount: *req.ContributionAmount,
		PeriodMonths:       *req.PeriodMonths,
	}, nil
}

// List — GET /api/v1/goals.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	uid, err := httpx.AuthUserID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	page, err := httpx.ParsePage(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	gs, err := h.svc.List(r.Context(), uid, page.Limit, page.Offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	items := make([]goalResponse, 0, len(gs))
	for _, g := range gs {
		items = append(items, toResponse(g))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewPageResponse(page, items))
}

// Get — GET /api/v1/goals/{id}.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	uid, err := httpx.AuthUserID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	id, err := httpx.PathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	g, err := h.svc.Get(r.Context(), uid, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toResponse(g))
}

// Patch — PATCH /api/v1/goals/{id}.
func (h *Handler) Patch(w http.ResponseWriter, r *http.Request) {
	uid, err := httpx.AuthUserID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	id, err := httpx.PathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req patchRequest
	if err := httpx.DecodeStrict(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	in, err := req.validate()
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	g, err := h.svc.Patch(r.Context(), uid, id, in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toResponse(g))
}

func (req patchRequest) validate() (PatchInput, error) {
	var in PatchInput
	var s1, s2, s3 string
	var p int
	if ok, err := req.Title.Decode("title", &s1); err != nil {
		return PatchInput{}, err
	} else if ok {
		in.Title = &s1
	}
	if ok, err := req.TargetAmount.Decode("target_amount", &s2); err != nil {
		return PatchInput{}, err
	} else if ok {
		in.TargetAmount = &s2
	}
	if ok, err := req.ContributionAmount.Decode("contribution_amount", &s3); err != nil {
		return PatchInput{}, err
	} else if ok {
		in.ContributionAmount = &s3
	}
	if ok, err := req.PeriodMonths.Decode("period_months", &p); err != nil {
		return PatchInput{}, err
	} else if ok {
		in.PeriodMonths = &p
	}
	return in, nil
}
