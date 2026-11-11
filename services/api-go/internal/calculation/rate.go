package calculation

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

// Rate — условная годовая ставка в десятитысячных долях процента: "6.0000" → 60000.
// Без чисел с плавающей точкой, как и деньги.
type Rate int64

// Диапазон ставки (§4.2): -50.0000..50.0000.
const (
	MinRate Rate = -50_0000
	MaxRate Rate = 50_0000
)

var errRateFormat = errors.New("invalid rate format")

var (
	rateRe    = regexp.MustCompile(`^-?(0|[1-9][0-9]?)(\.[0-9]{1,4})?$`)
	rateOutRe = regexp.MustCompile(`^-?(0|[1-9][0-9]?)\.[0-9]{4}$`)
)

// ParseRate разбирает Percent контракта ("6", "-12.5", "7.1234").
func ParseRate(s string) (Rate, error) {
	if !rateRe.MatchString(s) {
		return 0, errRateFormat
	}
	neg := strings.HasPrefix(s, "-")
	intPart, frac, _ := strings.Cut(strings.TrimPrefix(s, "-"), ".")
	for len(frac) < 4 {
		frac += "0"
	}
	i, err := strconv.ParseInt(intPart, 10, 64)
	if err != nil {
		return 0, errRateFormat
	}
	f, err := strconv.ParseInt(frac, 10, 64)
	if err != nil {
		return 0, errRateFormat
	}
	r := Rate(i*10000 + f)
	if neg {
		r = -r
	}
	return r, nil
}

// parseRateOut строго разбирает PercentOut (ровно 4 знака) из ответа Rust.
func parseRateOut(s string) (Rate, error) {
	if !rateOutRe.MatchString(s) {
		return 0, errRateFormat
	}
	return ParseRate(s)
}

// String — ровно 4 знака после точки; ноль всегда без знака ("0.0000").
func (r Rate) String() string {
	v := int64(r)
	sign := ""
	if v < 0 {
		sign = "-"
		v = -v // |v| ≤ 50 0000 по построению, переполнения нет
	}
	frac := strconv.FormatInt(v%10000, 10)
	return sign + strconv.FormatInt(v/10000, 10) + "." + strings.Repeat("0", 4-len(frac)) + frac
}
