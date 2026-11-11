package achievements

import (
	"net/http"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/httpx"
)

// Handler — GET /api/v1/achievements.
type Handler struct {
	svc *Service
}

// NewHandler создаёт обработчик.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

type achievementResponse struct {
	Code        string  `json:"code"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Unlocked    bool    `json:"unlocked"`
	EarnedAt    *string `json:"earned_at"`
}

// List возвращает справочник достижений со статусом текущего пользователя.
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
	list, err := h.svc.List(r.Context(), uid, page.Limit+1, page.Offset)
	if err != nil {
		httpx.WriteError(w, r, apperr.Internal(err))
		return
	}
	items := make([]achievementResponse, 0, len(list))
	for _, a := range list {
		item := achievementResponse{Code: a.Code, Title: a.Title, Description: a.Description}
		if a.EarnedAt != nil {
			ts := httpx.Timestamp(*a.EarnedAt)
			item.Unlocked, item.EarnedAt = true, &ts
		}
		items = append(items, item)
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewPageResponse(page, items))
}
