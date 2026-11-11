// Package money — денежные суммы в RUB как целое число копеек (мастер-план §4.2).
// Числа с плавающей точкой не используются: разбор и форматирование — над строками и int64.
package money

import (
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Kopecks — сумма в копейках. Максимум формата контракта (12 цифр + 2 знака) —
// 99 999 999 999 999 коп., что с большим запасом помещается в int64.
type Kopecks int64

// Лимиты MVP (§4.2) в копейках.
const (
	MinContribution Kopecks = 1                  // 0.01
	MaxContribution Kopecks = 1_000_000_00       // 1 000 000.00
	MinGoalTarget   Kopecks = 1_00               // 1.00
	MaxGoalTarget   Kopecks = 1_000_000_000_00   // 1 000 000 000.00
	MaxFormat       Kopecks = 999_999_999_999_99 // предел регулярного выражения контракта
)

// ErrFormat — строка не соответствует формату денежной суммы контракта.
var ErrFormat = errors.New("invalid money format")

// ErrOverflow — результат арифметики выходит за пределы int64.
var ErrOverflow = errors.New("money overflow")

// moneyRe — формат Money из contracts/openapi.yaml: без знака, ведущих нулей, экспоненты и пробелов.
var moneyRe = regexp.MustCompile(`^(0|[1-9][0-9]{0,11})(\.[0-9]{1,2})?$`)

// Parse разбирает строку вида "15", "15.5", "15.50" в копейки.
func Parse(s string) (Kopecks, error) {
	if !moneyRe.MatchString(s) {
		return 0, ErrFormat
	}
	intPart, frac, _ := strings.Cut(s, ".")
	for len(frac) < 2 {
		frac += "0"
	}
	// После проверки регулярным выражением обе части — цифры и в пределах int64.
	rub, err := strconv.ParseInt(intPart, 10, 64)
	if err != nil {
		return 0, ErrFormat
	}
	kop, err := strconv.ParseInt(frac, 10, 64)
	if err != nil {
		return 0, ErrFormat
	}
	return Kopecks(rub*100 + kop), nil
}

// outRe — формат MoneyOut контракта: ровно 2 знака после точки.
var outRe = regexp.MustCompile(`^(0|[1-9][0-9]{0,11})\.[0-9]{2}$`)

// ParseOut строго разбирает сумму в формате MoneyOut (ответы внутренних сервисов).
func ParseOut(s string) (Kopecks, error) {
	if !outRe.MatchString(s) {
		return 0, ErrFormat
	}
	return Parse(s)
}

// totalRe — агрегат из PostgreSQL (`SUM(...)::numeric(16,2)::text`): до 14 целых цифр,
// ровно 2 знака. 14 цифр + 2 знака помещаются в int64.
var totalRe = regexp.MustCompile(`^(0|[1-9][0-9]{0,13})\.[0-9]{2}$`)

// ParseTotal разбирает агрегат суммы, прочитанный из БД.
func ParseTotal(s string) (Kopecks, error) {
	if !totalRe.MatchString(s) {
		return 0, ErrFormat
	}
	intPart, frac, _ := strings.Cut(s, ".")
	rub, err := strconv.ParseInt(intPart, 10, 64)
	if err != nil {
		return 0, ErrFormat
	}
	kop, err := strconv.ParseInt(frac, 10, 64)
	if err != nil {
		return 0, ErrFormat
	}
	return Kopecks(rub*100 + kop), nil
}

// String форматирует сумму ровно с двумя знаками после точки: "1500.00", "-0.05".
func (k Kopecks) String() string {
	v := int64(k)
	sign := ""
	if v < 0 {
		sign = "-"
	}
	// Абсолютное значение через uint64, чтобы MinInt64 не переполнился.
	abs := uint64(v)
	if v < 0 {
		abs = uint64(-(v + 1)) + 1
	}
	frac := abs % 100
	out := sign + strconv.FormatUint(abs/100, 10) + "."
	if frac < 10 {
		out += "0"
	}
	return out + strconv.FormatUint(frac, 10)
}

// Add складывает суммы с проверкой переполнения.
func Add(a, b Kopecks) (Kopecks, error) {
	if (b > 0 && a > math.MaxInt64-b) || (b < 0 && a < math.MinInt64-b) {
		return 0, ErrOverflow
	}
	return a + b, nil
}

// InRange сообщает, лежит ли сумма в [lo, hi].
func (k Kopecks) InRange(lo, hi Kopecks) bool { return k >= lo && k <= hi }
