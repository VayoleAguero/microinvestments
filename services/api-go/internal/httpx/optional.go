package httpx

import (
	"bytes"
	"encoding/json"

	"microinvest/api/internal/apperr"
)

// Optional — поле PATCH-запроса, различающее «поле отсутствует» и «передан null»
// (encoding/json для указателей не отличает эти случаи). Значение разбирается позже,
// в Decode, чтобы ошибка содержала имя поля.
type Optional struct {
	set bool
	raw json.RawMessage
}

// UnmarshalJSON вызывается только для присутствующего поля, в том числе для null.
func (o *Optional) UnmarshalJSON(b []byte) error {
	o.set = true
	o.raw = append(o.raw[:0], b...)
	return nil
}

// IsSet — поле присутствовало в теле запроса.
func (o Optional) IsSet() bool { return o.set }

// Decode разбирает присутствующее поле в dst. Возвращает false, если поле отсутствует.
// null и значение неверного типа — 422 VALIDATION_ERROR с именем поля.
func (o Optional) Decode(field string, dst any) (bool, error) {
	if !o.set {
		return false, nil
	}
	if bytes.Equal(bytes.TrimSpace(o.raw), []byte("null")) {
		return false, apperr.Validation(field)
	}
	if err := json.Unmarshal(o.raw, dst); err != nil {
		return false, apperr.Validation(field)
	}
	return true, nil
}
