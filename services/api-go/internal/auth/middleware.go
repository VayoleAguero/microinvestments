package auth

import (
	"net/http"
	"strings"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/httpx"
)

// RequireAuth проверяет `Authorization: Bearer <jwt>` и кладёт UUID пользователя (sub) в контекст.
// Любая ошибка -> 401 без деталей; обработчик не вызывается, состояние не меняется.
func RequireAuth(tokens *TokenIssuer) httpx.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			scheme, token, found := strings.Cut(header, " ")
			if !found || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
				httpx.WriteError(w, r, apperr.Unauthenticated(""))
				return
			}
			userID, err := tokens.Parse(strings.TrimSpace(token))
			if err != nil {
				httpx.WriteError(w, r, apperr.Unauthenticated("Сессия недействительна или истекла, войдите снова"))
				return
			}
			next.ServeHTTP(w, r.WithContext(httpx.WithUserID(r.Context(), userID)))
		})
	}
}
