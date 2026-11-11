package transactions

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/httpx"
	"microinvest/api/internal/repository"
)

// Store — SQL-операции журнала.
type Store interface {
	List(ctx context.Context, userID, portfolioID uuid.UUID, limit, offset int) ([]Transaction, error)
}

// Handler — HTTP-обработчики /api/v1/portfolios/{id}/transactions.
type Handler struct {
	store Store
}

// NewHandler создаёт обработчик.
func NewHandler(store Store) *Handler { return &Handler{store: store} }

type transactionResponse struct {
	ID            string `json:"id"`
	PortfolioID   string `json:"portfolio_id"`
	Amount        string `json:"amount"`
	OperationType string `json:"operation_type"`
	CreatedAt     string `json:"created_at"`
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

func storeError(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return apperr.NotFound()
	}
	return apperr.Internal(err)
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
	ts, err := h.store.List(r.Context(), uid, pid, page.Limit+1, page.Offset)
	if err != nil {
		httpx.WriteError(w, r, storeError(err))
		return
	}
	items := make([]transactionResponse, 0, len(ts))
	for _, t := range ts {
		items = append(items, toResponse(t))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewPageResponse(page, items))
}
