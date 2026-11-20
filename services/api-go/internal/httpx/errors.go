package httpx

import (
	"log/slog"
	"net/http"
	"strconv"

	"microinvest/api/internal/apperr"
)

type errorBody struct {
	Error errorPayload `json:"error"`
}

type errorPayload struct {
	Code      string        `json:"code"`
	Message   string        `json:"message"`
	Details   *errorDetails `json:"details,omitempty"`
	RequestID string        `json:"request_id"`
}

type errorDetails struct {
	Field string `json:"field"`
}

// statusAndCode отображает категорию ошибки в HTTP-статус и код контракта.
func statusAndCode(k apperr.Kind) (int, string) {
	switch k {
	case apperr.KindValidation:
		return http.StatusUnprocessableEntity, "VALIDATION_ERROR"
	case apperr.KindMalformedJSON:
		return http.StatusBadRequest, "VALIDATION_ERROR"
	case apperr.KindUnauthenticated:
		return http.StatusUnauthorized, "UNAUTHENTICATED"
	case apperr.KindForbidden:
		return http.StatusForbidden, "FORBIDDEN"
	case apperr.KindNotFound:
		return http.StatusNotFound, "NOT_FOUND"
	case apperr.KindConflict:
		return http.StatusConflict, "CONFLICT"
	case apperr.KindIdempotencyConflict:
		return http.StatusConflict, "IDEMPOTENCY_CONFLICT"
	case apperr.KindRateLimited:
		return http.StatusTooManyRequests, "RATE_LIMITED"
	case apperr.KindPayloadTooLarge:
		return http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE"
	case apperr.KindOutOfRange:
		return http.StatusUnprocessableEntity, "OUT_OF_RANGE"
	case apperr.KindCalculationUnavailable:
		return http.StatusServiceUnavailable, "CALCULATION_UNAVAILABLE"
	case apperr.KindMarketUnavailable:
		return http.StatusServiceUnavailable, "MARKET_DATA_UNAVAILABLE"
	case apperr.KindServiceUnavailable:
		return http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE"
	case apperr.KindModuleLocked:
		return http.StatusConflict, "MODULE_LOCKED"
	case apperr.KindBadGateway:
		return http.StatusBadGateway, "BAD_GATEWAY"
	default:
		return http.StatusInternalServerError, "INTERNAL_ERROR"
	}
}

// WriteError пишет ошибку в едином формате. Неизвестные ошибки становятся 500 без деталей;
// внутренняя причина уходит только в лог.
func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	ae, ok := apperr.As(err)
	if !ok {
		ae = apperr.Internal(err)
	}
	status, code := statusAndCode(ae.Kind)
	if status >= 500 {
		slog.ErrorContext(r.Context(), "request failed",
			"request_id", RequestID(r.Context()), "code", code, "error", errString(ae.Cause))
	}
	if ae.Kind == apperr.KindUnauthenticated {
		w.Header().Set("WWW-Authenticate", `Bearer realm="microinvest"`)
	}
	if ae.Kind == apperr.KindRateLimited && ae.RetryAfterSeconds > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(ae.RetryAfterSeconds))
	}
	body := errorBody{Error: errorPayload{
		Code:      code,
		Message:   ae.Message,
		RequestID: RequestID(r.Context()),
	}}
	if ae.Field != "" {
		body.Error.Details = &errorDetails{Field: ae.Field}
	}
	WriteJSON(w, status, body)
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
