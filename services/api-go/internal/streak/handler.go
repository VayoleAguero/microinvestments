package streak

import (
	"errors"
	"net/http"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/httpx"
)

// Handler — GET /api/v1/learning/streak.
type Handler struct{ svc *Service }

// NewHandler создаёт обработчик.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Get отдаёт серию текущего пользователя (user_id — только из JWT).
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	uid, err := httpx.AuthUserID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	s, err := h.svc.Get(r.Context(), uid)
	if errors.Is(err, ErrUserGone) {
		httpx.WriteError(w, r, apperr.Unauthenticated("Сессия недействительна или истекла, войдите снова"))
		return
	}
	if err != nil {
		httpx.WriteError(w, r, apperr.Internal(err))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, s)
}
