// Package ideas — учебная подсказка «куда вложить накопления» (доработка E8).
//
// Go строит модельное распределение по классам инструментов (вклад, денежный рынок, ОФЗ,
// корпоративные облигации, акции через индексный фонд, золото) по сроку цели и риск-профилю.
// Справочные ставки — из market_reference.json (дата «по состоянию на» и источники в ответе).
// Названий конкретных фондов, брокеров и тикеров нет; Rust не вызывается; в БД ничего не пишется.
package ideas

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"microinvest/api/internal/calculation"
	"microinvest/api/internal/money"
)

// Disclaimer — обязательное предупреждение подсказки.
const Disclaimer = "Учебная модель распределения, а не индивидуальная инвестиционная рекомендация. " +
	"Доходности — справочные оценки до налогов и комиссий, они не гарантированы."

// Risk — риск-профиль.
type Risk string

// Риск-профили.
const (
	Conservative Risk = "conservative"
	Balanced     Risk = "balanced"
	Aggressive   Risk = "aggressive"
)

// ParseRisk разбирает риск-профиль; пустая строка — balanced.
func ParseRisk(s string) (Risk, bool) {
	switch Risk(s) {
	case "":
		return Balanced, true
	case Conservative, Balanced, Aggressive:
		return Risk(s), true
	}
	return "", false
}

// Horizon — корзина срока цели.
type Horizon string

// Корзины срока.
const (
	Short    Horizon = "short"     // до 12 месяцев
	Medium   Horizon = "medium"    // 12–35
	Long     Horizon = "long"      // 36–83
	VeryLong Horizon = "very_long" // 84+
)

// HorizonOf возвращает корзину по сроку в месяцах.
func HorizonOf(months int) Horizon {
	switch {
	case months < 12:
		return Short
	case months < 36:
		return Medium
	case months < 84:
		return Long
	}
	return VeryLong
}

var horizonLabels = map[Horizon]string{
	Short:    "до года",
	Medium:   "1–3 года",
	Long:     "3–7 лет",
	VeryLong: "больше 7 лет",
}

var horizonNotes = map[Horizon]string{
	Short:    "Срок меньше года: акции и золото не включаются при любом профиле — к нужной дате они могут оказаться в просадке.",
	Medium:   "Срок 1–3 года: основа — облигации и денежный рынок, акций немного, чтобы падение рынка не сорвало цель.",
	Long:     "Срок 3–7 лет: акции уже успевают восстановиться после падений и становятся заметной частью плана.",
	VeryLong: "Срок больше 7 лет: время работает на вас — основная часть может быть в акциях, облигации сглаживают просадки.",
}

// share — доля класса инструмента в процентах.
type share struct {
	Code    string
	Percent int
}

// plans — модельные распределения: [срок][профиль]. Сумма долей — 100.
var plans = map[Horizon]map[Risk][]share{
	Short: {
		Conservative: {{"deposit", 50}, {"money_market", 50}},
		Balanced:     {{"deposit", 30}, {"money_market", 50}, {"ofz", 20}},
		Aggressive:   {{"money_market", 50}, {"ofz", 50}},
	},
	Medium: {
		Conservative: {{"money_market", 40}, {"ofz", 50}, {"corp_bonds", 10}},
		Balanced:     {{"money_market", 20}, {"ofz", 40}, {"corp_bonds", 20}, {"stocks", 20}},
		Aggressive:   {{"money_market", 10}, {"ofz", 30}, {"corp_bonds", 20}, {"stocks", 40}},
	},
	Long: {
		Conservative: {{"money_market", 15}, {"ofz", 45}, {"corp_bonds", 15}, {"stocks", 20}, {"gold", 5}},
		Balanced:     {{"money_market", 10}, {"ofz", 30}, {"corp_bonds", 15}, {"stocks", 40}, {"gold", 5}},
		Aggressive:   {{"ofz", 20}, {"corp_bonds", 15}, {"stocks", 60}, {"gold", 5}},
	},
	VeryLong: {
		Conservative: {{"ofz", 40}, {"corp_bonds", 15}, {"stocks", 35}, {"gold", 10}},
		Balanced:     {{"ofz", 25}, {"corp_bonds", 10}, {"stocks", 55}, {"gold", 10}},
		Aggressive:   {{"ofz", 10}, {"corp_bonds", 10}, {"stocks", 70}, {"gold", 10}},
	},
}

// Steps — общий порядок действий, одинаковый для всех планов.
var Steps = []string{
	"Сначала — подушка безопасности на 3–6 месяцев расходов и закрытые дорогие кредиты. Инвестировать стоит только свободные деньги.",
	"Откройте брокерский счёт или ИИС у брокера с лицензией Банка России. Лицензию проверьте в справочнике участников финансового рынка на cbr.ru.",
	"Каждый месяц раскладывайте взнос по долям плана. Автопополнение в день зарплаты помогает не пропускать.",
	"Раз в год или когда доля ушла от плана больше чем на 5 п. п. — верните доли к плану (ребалансировка).",
	"Не продавайте в панике: падения — нормальная часть инвестиций. Пересматривайте план, только если изменились цель или срок.",
}

// Warnings — признаки опасных предложений.
var Warnings = []string{
	"Гарантированной доходности на рынке не бывает. Обещание «гарантированных 30 % в месяц» — признак мошенничества.",
	"Не инвестируйте в долг и не переводите деньги «личному менеджеру» на карту — только на счёт у лицензированного брокера.",
}

// Instrument — справочные сведения о классе инструмента.
type Instrument struct {
	Code                string   `json:"code"`
	Title               string   `json:"title"`
	ExpectedRatePercent string   `json:"expected_rate_percent"`
	RateRange           string   `json:"rate_range"`
	RiskLevel           string   `json:"risk_level"`
	Liquidity           string   `json:"liquidity"`
	Why                 string   `json:"why"`
	HowToBuy            []string `json:"how_to_buy"`

	rate calculation.Rate
}

// Source — источник справочных данных.
type Source struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

// Market — справочные рыночные данные на дату AsOf.
type Market struct {
	AsOf           string   `json:"as_of"`
	KeyRatePercent string   `json:"key_rate_percent"`
	Summary        string   `json:"summary"`
	Sources        []Source `json:"sources"`
	// Funds — биржевые фонды по классам (тикеры MOEX) для подбора покупок (E8).
	Funds       map[string][]string `json:"funds"`
	Instruments []Instrument        `json:"instruments"`

	byCode map[string]*Instrument
}

//go:embed market_reference.json
var marketJSON []byte

var dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// LoadMarket разбирает и проверяет встроенные справочные данные.
func LoadMarket() (*Market, error) { return parseMarket(marketJSON) }

func parseMarket(raw []byte) (*Market, error) {
	var m Market
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("market reference: %w", err)
	}
	if !dateRe.MatchString(m.AsOf) {
		return nil, errors.New("market reference: as_of must be YYYY-MM-DD")
	}
	if _, err := calculation.ParseRate(m.KeyRatePercent); err != nil {
		return nil, errors.New("market reference: bad key_rate_percent")
	}
	if len(m.Sources) == 0 {
		return nil, errors.New("market reference: no sources")
	}
	for _, s := range m.Sources {
		if !strings.HasPrefix(s.URL, "https://") || s.Title == "" {
			return nil, fmt.Errorf("market reference: bad source %q", s.URL)
		}
	}
	for class, list := range m.Funds {
		if len(list) == 0 {
			return nil, fmt.Errorf("market reference: no funds for %s", class)
		}
	}
	m.byCode = make(map[string]*Instrument, len(m.Instruments))
	for i := range m.Instruments {
		in := &m.Instruments[i]
		r, err := calculation.ParseRate(in.ExpectedRatePercent)
		if err != nil || r < 0 || r > calculation.MaxRate {
			return nil, fmt.Errorf("market reference: bad rate for %s", in.Code)
		}
		if in.Title == "" || in.Why == "" || len(in.HowToBuy) == 0 {
			return nil, fmt.Errorf("market reference: incomplete instrument %s", in.Code)
		}
		switch in.RiskLevel {
		case "low", "medium", "high":
		default:
			return nil, fmt.Errorf("market reference: bad risk_level for %s", in.Code)
		}
		if _, dup := m.byCode[in.Code]; dup {
			return nil, fmt.Errorf("market reference: duplicate %s", in.Code)
		}
		in.rate = r
		m.byCode[in.Code] = in
	}
	for h, byRisk := range plans {
		for r, shares := range byRisk {
			sum := 0
			for _, s := range shares {
				if m.byCode[s.Code] == nil {
					return nil, fmt.Errorf("plan %s/%s: unknown instrument %s", h, r, s.Code)
				}
				sum += s.Percent
			}
			if sum != 100 {
				return nil, fmt.Errorf("plan %s/%s: shares sum %d", h, r, sum)
			}
		}
	}
	return &m, nil
}

// Allocation — доля плана с суммой из ежемесячного взноса.
type Allocation struct {
	Instrument   *Instrument
	SharePercent int
	// MonthlyAmount — часть ежемесячного взноса; nil, если взнос не известен.
	MonthlyAmount *money.Kopecks
}

// Plan — модельный план.
type Plan struct {
	Risk                Risk
	HorizonMonths       int
	Horizon             Horizon
	HorizonLabel        string
	HorizonNote         string
	ExpectedRatePercent string
	MonthlyContribution *money.Kopecks
	Allocations         []Allocation
}

// Build строит план по сроку, профилю и (необязательному) ежемесячному взносу.
// Взнос делится по долям в копейках; остаток от округления добавляется к самой крупной доле,
// поэтому сумма частей всегда равна взносу.
func (m *Market) Build(months int, risk Risk, monthly *money.Kopecks) Plan {
	h := HorizonOf(months)
	shares := plans[h][risk]
	p := Plan{
		Risk:                risk,
		HorizonMonths:       months,
		Horizon:             h,
		HorizonLabel:        horizonLabels[h],
		HorizonNote:         horizonNotes[h],
		MonthlyContribution: monthly,
		Allocations:         make([]Allocation, 0, len(shares)),
	}
	// Средневзвешенная ставка: Rate хранит 1e-4 %, доли — целые проценты.
	var weighted int64
	largest := 0
	var allotted money.Kopecks
	for i, s := range shares {
		in := m.byCode[s.Code]
		weighted += int64(in.rate) * int64(s.Percent)
		a := Allocation{Instrument: in, SharePercent: s.Percent}
		if monthly != nil {
			part := money.Kopecks(int64(*monthly) * int64(s.Percent) / 100)
			allotted += part
			a.MonthlyAmount = &part
		}
		if s.Percent > shares[largest].Percent {
			largest = i
		}
		p.Allocations = append(p.Allocations, a)
	}
	if monthly != nil {
		rest := *p.Allocations[largest].MonthlyAmount + (*monthly - allotted)
		p.Allocations[largest].MonthlyAmount = &rest
	}
	p.ExpectedRatePercent = formatRate(weighted / 100)
	return p
}

// formatRate форматирует Rate (1e-4 %) с двумя знаками, округляя половину вверх.
func formatRate(r int64) string {
	hundredths := (r + 50) / 100
	return strconv.FormatInt(hundredths/100, 10) + "." + fmt.Sprintf("%02d", hundredths%100)
}
