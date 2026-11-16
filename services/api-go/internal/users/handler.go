// Package users — профиль текущего пользователя (GET /api/v1/me).
package users

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/httpx"
	"microinvest/api/internal/repository"
)

// Store — чтение пользователя по ID.
type Store interface {
	ByID(ctx context.Context, id uuid.UUID) (repository.User, error)
}

// Handler — обработчик профиля.
type Handler struct {
	store Store
}

// NewHandler создаёт обработчик.
func NewHandler(store Store) *Handler { return &Handler{store: store} }

type userResponse struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	CreatedAt string `json:"created_at"`
}

// Me — GET /api/v1/me. user_id берётся только из контекста (sub проверенного JWT).
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	uid, ok := httpx.UserID(r.Context())
	if !ok {
		httpx.WriteError(w, r, apperr.Unauthenticated(""))
		return
	}
	u, err := h.store.ByID(r.Context(), uid)
	if errors.Is(err, repository.ErrNotFound) {
		// Токен валиден, но пользователя больше нет — сессия недействительна.
		httpx.WriteError(w, r, apperr.Unauthenticated("Сессия недействительна или истекла, войдите снова"))
		return
	}
	if err != nil {
		httpx.WriteError(w, r, apperr.Internal(err))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, userResponse{
		ID:        u.ID.String(),
		Email:     u.Email,
		CreatedAt: u.CreatedAt.UTC().Format(time.RFC3339),
	})
}
