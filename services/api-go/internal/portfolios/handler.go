package portfolios

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/httpx"
	"microinvest/api/internal/repository"
)

// Disclaimer — обязательное предупреждение учебного режима (§1, §6.4).
const Disclaimer = "Все суммы и операции виртуальные"

// Store — чтение портфелей пользователя.
type Store interface {
	List(ctx context.Context, userID uuid.UUID, limit, offset int) ([]Portfolio, error)
	Get(ctx context.Context, userID, id uuid.UUID) (Portfolio, error)
}

// Handler — HTTP-обработчики /api/v1/portfolios. Логика сводится к чтению, поэтому
// отдельного сервисного слоя нет: владелец берётся из JWT и передаётся в SQL.
type Handler struct {
	store Store
}

// NewHandler создаёт обработчик.
func NewHandler(store Store) *Handler { return &Handler{store: store} }

type portfolioResponse struct {
	ID               string `json:"id"`
	Title            string `json:"title"`
	BaseCurrency     string `json:"base_currency"`
	TotalContributed string `json:"total_contributed"`
	TransactionCount int64  `json:"transaction_count"`
	Disclaimer       string `json:"disclaimer"`
	CreatedAt        string `json:"created_at"`
}

func toResponse(p Portfolio) portfolioResponse {
	return portfolioResponse{
		ID:               p.ID.String(),
		Title:            p.Title,
		BaseCurrency:     p.BaseCurrency,
		TotalContributed: p.TotalContributed.String(),
		TransactionCount: p.TransactionCount,
		Disclaimer:       Disclaimer,
		CreatedAt:        httpx.Timestamp(p.CreatedAt),
	}
}

// List — GET /api/v1/portfolios.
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
	ps, err := h.store.List(r.Context(), uid, page.Limit+1, page.Offset)
	if err != nil {
		httpx.WriteError(w, r, apperr.Internal(err))
		return
	}
	items := make([]portfolioResponse, 0, len(ps))
	for _, p := range ps {
		items = append(items, toResponse(p))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewPageResponse(page, items))
}

// Get — GET /api/v1/portfolios/{id}. Чужой или несуществующий портфель — 404.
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
	p, err := h.store.Get(r.Context(), uid, id)
	if errors.Is(err, repository.ErrNotFound) {
		httpx.WriteError(w, r, apperr.NotFound())
		return
	}
	if err != nil {
		httpx.WriteError(w, r, apperr.Internal(err))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toResponse(p))
}
