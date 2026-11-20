package auth

import (
	"net"
	"net/http"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/httpx"
)

// Handler — HTTP-обработчики /api/v1/auth/*.
type Handler struct {
	svc *Service
}

// NewHandler создаёт обработчик.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

type credentialsRequest struct {
	Email    *string `json:"email"`
	Password *string `json:"password"`
}

type authUser struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

type authResponse struct {
	User        authUser `json:"user"`
	AccessToken string   `json:"access_token"`
	TokenType   string   `json:"token_type"`
	ExpiresIn   int      `json:"expires_in"`
}

func decodeCredentials(w http.ResponseWriter, r *http.Request) (email, password string, err error) {
	var req credentialsRequest
	if err := httpx.DecodeStrict(w, r, &req); err != nil {
		return "", "", err
	}
	if req.Email == nil {
		return "", "", apperr.ValidationMsg("email", "Укажите email")
	}
	if req.Password == nil {
		return "", "", apperr.ValidationMsg("password", "Укажите пароль")
	}
	return *req.Email, *req.Password, nil
}

// Register — POST /api/v1/auth/register.
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	email, password, err := decodeCredentials(w, r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	res, err := h.svc.Register(r.Context(), ClientIP(r), email, password)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	writeAuth(w, http.StatusCreated, res)
}

// Login — POST /api/v1/auth/login.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	email, password, err := decodeCredentials(w, r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	res, err := h.svc.Login(r.Context(), ClientIP(r), email, password)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	writeAuth(w, http.StatusOK, res)
}

func writeAuth(w http.ResponseWriter, status int, res Result) {
	httpx.WriteJSON(w, status, authResponse{
		User:        authUser{ID: res.UserID.String(), Email: res.Email},
		AccessToken: res.AccessToken,
		TokenType:   "Bearer",
		ExpiresIn:   res.ExpiresIn,
	})
}

// ClientIP — адрес клиента для лимитера входов.
// За шлюзом (E9) r.RemoteAddr — адрес шлюза, поэтому берётся адрес из контекста: его кладёт
// svcauth.Middleware только после проверки HMAC-подписи шлюза. X-Forwarded-For не читается:
// заголовок подделывается клиентом (см. docs/SECURITY.md). Без шлюза (тесты) — r.RemoteAddr.
func ClientIP(r *http.Request) string {
	if ip := httpx.ClientIP(r.Context()); ip != "" {
		return ip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
