// Package users — профиль текущего пользователя (GET/PATCH /api/v1/me).
package users

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/httpx"
	"microinvest/api/internal/repository"
	"microinvest/api/internal/streak"
)

// TimeZoneChangeInterval — пояс можно менять не чаще раза в сутки (E2 §2 п.6).
const TimeZoneChangeInterval = 24 * time.Hour

// Store — чтение и изменение пользователя по ID.
type Store interface {
	ByID(ctx context.Context, id uuid.UUID) (repository.User, error)
	SetTimeZone(ctx context.Context, id uuid.UUID, tz string, now time.Time, minInterval time.Duration) (repository.User, error)
}

// Handler — обработчик профиля.
type Handler struct {
	store Store
	now   func() time.Time
}

// NewHandler создаёт обработчик; now — часы сервиса.
func NewHandler(store Store, now func() time.Time) *Handler { return &Handler{store: store, now: now} }

type userResponse struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	CreatedAt string `json:"created_at"`
	TimeZone  string `json:"time_zone"`
}

func toResponse(u repository.User) userResponse {
	return userResponse{
		ID:        u.ID.String(),
		Email:     u.Email,
		CreatedAt: u.CreatedAt.UTC().Format(time.RFC3339),
		TimeZone:  u.TimeZone,
	}
}

var errSessionGone = apperr.Unauthenticated("Сессия недействительна или истекла, войдите снова")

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
		httpx.WriteError(w, r, errSessionGone)
		return
	}
	if err != nil {
		httpx.WriteError(w, r, apperr.Internal(err))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toResponse(u))
}

type patchRequest struct {
	TimeZone *string `json:"time_zone"`
}

// Patch — PATCH /api/v1/me: смена часового пояса (IANA), не чаще раза в 24 ч.
func (h *Handler) Patch(w http.ResponseWriter, r *http.Request) {
	uid, ok := httpx.UserID(r.Context())
	if !ok {
		httpx.WriteError(w, r, apperr.Unauthenticated(""))
		return
	}
	var req patchRequest
	if err := httpx.DecodeStrict(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if req.TimeZone == nil {
		httpx.WriteError(w, r, apperr.ValidationMsg("time_zone", "Укажите часовой пояс"))
		return
	}
	tz := strings.TrimSpace(*req.TimeZone)
	if !streak.ValidTimeZone(tz) {
		httpx.WriteError(w, r, apperr.ValidationMsg("time_zone", "Неизвестный часовой пояс"))
		return
	}
	u, err := h.store.SetTimeZone(r.Context(), uid, tz, h.now(), TimeZoneChangeInterval)
	var tooSoon repository.ErrTimeZoneChangeTooSoon
	switch {
	case err == nil:
		httpx.WriteJSON(w, http.StatusOK, toResponse(u))
	case errors.As(err, &tooSoon):
		httpx.WriteError(w, r, apperr.TimeZoneChangeLimit(int(math.Ceil(tooSoon.RetryAfter.Seconds()))))
	case errors.Is(err, repository.ErrNotFound):
		httpx.WriteError(w, r, errSessionGone)
	default:
		httpx.WriteError(w, r, apperr.Internal(err))
	}
}
