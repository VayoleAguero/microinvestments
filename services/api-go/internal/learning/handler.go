package learning

import (
	"errors"
	"net/http"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/httpx"
	"microinvest/api/internal/repository"
)

// Handler — HTTP-обработчики /api/v1/learning/*.
type Handler struct {
	repo *Repository
}

// NewHandler создаёт обработчик.
func NewHandler(repo *Repository) *Handler { return &Handler{repo: repo} }

// ListModules — GET /api/v1/learning/modules.
func (h *Handler) ListModules(w http.ResponseWriter, r *http.Request) {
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
	ms, err := h.repo.ListModules(r.Context(), uid, page.Limit+1, page.Offset)
	if err != nil {
		httpx.WriteError(w, r, apperr.Internal(err))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewPageResponse(page, ms))
}

// GetModule — GET /api/v1/learning/modules/{id}.
func (h *Handler) GetModule(w http.ResponseWriter, r *http.Request) {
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
	m, err := h.repo.GetModule(r.Context(), uid, id)
	if errors.Is(err, repository.ErrNotFound) {
		httpx.WriteError(w, r, apperr.NotFound())
		return
	}
	if err != nil {
		httpx.WriteError(w, r, apperr.Internal(err))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, m)
}
