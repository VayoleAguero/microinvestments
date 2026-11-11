package transactions

import (
	"net/http"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/httpx"
)

// Handler — HTTP-обработчики /api/v1/portfolios/{id}/transactions.
type Handler struct {
	svc *Service
}

// NewHandler создаёт обработчик.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

type transactionResponse struct {
	ID            string `json:"id"`
	PortfolioID   string `json:"portfolio_id"`
	Amount        string `json:"amount"`
	OperationType string `json:"operation_type"`
	CreatedAt     string `json:"created_at"`
}

type contributionRequest struct {
	Amount        *string `json:"amount"`
	OperationType *string `json:"operation_type"`
}

type contributionResponse struct {
	Transaction             transactionResponse `json:"transaction"`
	CurrentTotalContributed string              `json:"current_total_contributed"`
}

func toResponse(t Transaction) transactionResponse {
	return transactionResponse{
		ID:            t.ID.String(),
		PortfolioID:   t.PortfolioID.String(),
		Amount:        t.Amount.String(),
		OperationType: t.OperationType,
		CreatedAt:     httpx.Timestamp(t.CreatedAt),
	}
}

// List — GET /api/v1/portfolios/{id}/transactions.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	uid, err := httpx.AuthUserID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	pid, err := httpx.PathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	page, err := httpx.ParsePage(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ts, err := h.svc.List(r.Context(), uid, pid, page.Limit, page.Offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	items := make([]transactionResponse, 0, len(ts))
	for _, t := range ts {
		items = append(items, toResponse(t))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewPageResponse(page, items))
}

// Create — POST /api/v1/portfolios/{id}/transactions (идемпотентно по Idempotency-Key).
// Новая операция → 201; повтор с тем же ключом и тем же нормализованным телом → 200
// с прежними id/created_at; тот же ключ с другим телом → 409. Rust не вызывается.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	uid, err := httpx.AuthUserID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	key, err := httpx.IdempotencyKey(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	pid, err := httpx.PathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req contributionRequest
	if err := httpx.DecodeStrict(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if req.Amount == nil {
		httpx.WriteError(w, r, apperr.ValidationMsg("amount", "Укажите сумму взноса"))
		return
	}
	if req.OperationType == nil {
		httpx.WriteError(w, r, apperr.ValidationMsg("operation_type", "Укажите тип операции"))
		return
	}
	res, err := h.svc.Contribute(r.Context(), uid, pid, key, ContributionInput{
		Amount:        *req.Amount,
		OperationType: *req.OperationType,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	status := http.StatusOK
	if res.Created {
		status = http.StatusCreated
	}
	httpx.WriteJSON(w, status, contributionResponse{
		Transaction:             toResponse(res.Transaction),
		CurrentTotalContributed: res.TotalContributed.String(),
	})
}
