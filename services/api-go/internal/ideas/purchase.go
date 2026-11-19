package ideas

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"microinvest/api/internal/market"
	"microinvest/api/internal/money"
)

// Пороги диверсификации внутри класса (в копейках).
const (
	// TwoFundsFrom — с этой суммы класс делится между двумя фондами разных управляющих компаний.
	TwoFundsFrom money.Kopecks = 20_000_00
	// SharesFrom — с этой суммы на акции часть идёт в акции лидеров разных секторов индекса.
	SharesFrom money.Kopecks = 60_000_00
	// MaxLeaders — сколько секторов-лидеров брать максимум.
	MaxLeaders = 5
	// leadersPercent — доля «акций лидеров» в классе акций; остальное — индексный фонд.
	leadersPercent = 60
	// MaxLadder — ступеней «лесенки» ОФЗ.
	MaxLadder = 3
	// minOFZLots — меньше этого числа лотов ОФЗ «лесенка» теряет смысл — берётся фонд ОФЗ.
	minOFZLots = 3
	// minOFZMaturity — ОФЗ, которым до погашения меньше этого, не берутся.
	minOFZMaturity = 90 * 24 * time.Hour
)

// sectors — отрасль бумаг индекса Мосбиржи: не больше одной бумаги на сектор.
// Бумаги вне справочника считаются отдельным сектором каждая.
var sectors = map[string]string{
	"SBER": "Финансы", "SBERP": "Финансы", "T": "Финансы", "VTBR": "Финансы", "MOEX": "Финансы",
	"CBOM": "Финансы", "BSPB": "Финансы", "SVCB": "Финансы", "RENI": "Финансы",
	"LKOH": "Нефть и газ", "ROSN": "Нефть и газ", "GAZP": "Нефть и газ", "NVTK": "Нефть и газ",
	"TATN": "Нефть и газ", "TATNP": "Нефть и газ", "SNGS": "Нефть и газ", "SNGSP": "Нефть и газ",
	"SIBN": "Нефть и газ", "BANEP": "Нефть и газ", "TRNFP": "Нефть и газ",
	"GMKN": "Металлы и добыча", "PLZL": "Металлы и добыча", "CHMF": "Металлы и добыча",
	"NLMK": "Металлы и добыча", "MAGN": "Металлы и добыча", "ALRS": "Металлы и добыча",
	"RUAL": "Металлы и добыча", "UGLD": "Металлы и добыча", "ENPG": "Металлы и добыча", "SELG": "Металлы и добыча",
	"MGNT": "Потребительский сектор", "X5": "Потребительский сектор", "OZON": "Потребительский сектор",
	"MDMG": "Потребительский сектор", "LENT": "Потребительский сектор",
	"YDEX": "Технологии", "HEAD": "Технологии", "POSI": "Технологии", "ASTR": "Технологии", "VKCO": "Технологии",
	"MTSS": "Телекоммуникации", "RTKM": "Телекоммуникации",
	"IRAO": "Электроэнергетика", "HYDR": "Электроэнергетика", "FEES": "Электроэнергетика", "UPRO": "Электроэнергетика",
	"PHOR": "Удобрения и химия", "AKRN": "Удобрения и химия",
	"AFLT": "Транспорт", "FLOT": "Транспорт",
	"PIKK": "Девелопмент", "SMLT": "Девелопмент", "LSRG": "Девелопмент",
	"AFKS": "Холдинги",
}

// Order — одна покупка.
type Order struct {
	Class      string
	ClassTitle string
	Kind       string // deposit, fund, share, bond
	SecID      string
	Name       string
	Lots       int64
	LotSize    int64
	LotPrice   money.Kopecks
	Cost       money.Kopecks
	Yield      string // доходность к погашению ОФЗ, "" — нет
	Maturity   string // дата погашения ОФЗ, "" — нет
	Sector     string
	Reason     string

	target   money.Kopecks
	lotMicro int64
}

// ClassTotal — цель и факт по классу.
type ClassTotal struct {
	Class         string
	Title         string
	TargetPercent int
	Target        money.Kopecks
	Actual        money.Kopecks
}

// Purchase — подбор покупок на сумму.
type Purchase struct {
	Amount    money.Kopecks
	Plan      Plan
	Orders    []Order
	Invested  money.Kopecks
	CashLeft  money.Kopecks
	Classes   []ClassTotal
	Notes     []string
	FetchedAt time.Time
	Stale     bool
}

// FundTickers — все тикеры фондов справочника (котируются всегда).
func (m *Market) FundTickers() []string {
	var out []string
	for _, list := range m.Funds {
		out = append(out, list...)
	}
	sort.Strings(out)
	return out
}

// Purchase раскладывает amount по плану (срок, профиль) на конкретные бумаги биржи целыми лотами.
//
// Правила «опытного инвестора»:
//   - доли классов — из модельного плана (срок цели и риск-профиль);
//   - внутри класса — не всё в одно: от TwoFundsFrom — два фонда разных управляющих компаний,
//     для акций от SharesFrom — индексный фонд плюс лидеры разных секторов индекса (≤ 1 бумаги на сектор),
//     ОФЗ — «лесенка» до MaxLadder выпусков с погашением до срока цели;
//   - фонды выбираются по ликвидности (обороту за день);
//   - покупаются только целые лоты; недобор распределяется по самому большому отставанию от цели,
//     остаток — в фонд денежного рынка, чтобы деньги не простаивали.
func (m *Market) Purchase(snap *market.Snapshot, amount money.Kopecks, months int, risk Risk, now time.Time) Purchase {
	plan := m.Build(months, risk, &amount)
	p := Purchase{Amount: amount, Plan: plan, FetchedAt: snap.FetchedAt, Stale: snap.Stale}
	if amount <= 0 {
		p.Notes = append(p.Notes, "Сумма накоплений пока 0 ₽ — добавьте взнос, и подбор покажет, что купить.")
		return p
	}

	var pending money.Kopecks // бюджет классов, для которых на бирже нечего купить
	var orders []Order
	for _, a := range plan.Allocations {
		code, title, target := a.Instrument.Code, a.Instrument.Title, *a.MonthlyAmount
		p.Classes = append(p.Classes, ClassTotal{Class: code, Title: title, TargetPercent: a.SharePercent, Target: target})
		var got []Order
		switch code {
		case "deposit":
			got = []Order{{Kind: "deposit", Name: "Накопительный счёт или вклад", target: target,
				Reason: "Срок меньше года: часть денег — в банке, застрахованном АСВ (до 1,4 млн ₽), с доступом без потерь."}}
		case "ofz":
			got = m.ofzOrders(snap, target, months, now)
		case "stocks":
			got = m.stockOrders(snap, target)
		default:
			got = m.fundOrders(snap, code, target)
		}
		if len(got) == 0 {
			pending += target
			p.Notes = append(p.Notes, fmt.Sprintf("Для класса «%s» сейчас нет торгуемых бумаг — его доля перенесена в денежный рынок.", title))
			continue
		}
		for i := range got {
			got[i].Class, got[i].ClassTitle = code, title
		}
		orders = append(orders, got...)
	}
	if pending > 0 {
		mm := m.fundOrders(snap, "money_market", pending)
		if len(mm) == 0 {
			mm = []Order{{Kind: "deposit", Name: "Накопительный счёт или вклад", target: pending,
				Reason: "Биржевых бумаг для этой части нет — пусть деньги лежат на счёте в банке."}}
		}
		for i := range mm {
			mm[i].Class, mm[i].ClassTitle = "money_market", "Фонды денежного рынка"
		}
		orders = mergeTargets(orders, mm)
	}

	// Деньги — в копейках; цена лота хранится в микрорублях, чтобы паи по 2,137 ₽ не накапливали
	// ошибку округления: стоимость n лотов = round(n × цена лота).
	costOf := func(o *Order, lots int64) money.Kopecks {
		return money.Kopecks(market.RoundMicroToKopecks(o.lotMicro * lots))
	}
	// maxLots — сколько лотов можно докупить к уже купленным так, чтобы приращение стоимости
	// уместилось в budget.
	maxLots := func(o *Order, budget money.Kopecks) int64 {
		if budget <= 0 {
			return 0
		}
		n := int64(budget) * 10_000 / o.lotMicro
		for n > 0 && costOf(o, o.Lots+n)-o.Cost > budget {
			n--
		}
		return n
	}
	buy := func(o *Order, lots int64) money.Kopecks {
		before := o.Cost
		o.Lots += lots
		o.Cost = costOf(o, o.Lots)
		return o.Cost - before
	}

	// 1) Целые лоты в пределах цели каждой позиции; вклад — на всю сумму.
	var spent money.Kopecks
	for i := range orders {
		o := &orders[i]
		if o.Kind == "deposit" {
			o.Cost = o.target
		} else {
			buy(o, maxLots(o, o.target))
		}
		spent += o.Cost
	}
	// 2) Недобор — по одному лоту туда, где отставание от цели больше, если лот помещается в остаток.
	left := amount - spent
	for {
		best := -1
		var bestGap money.Kopecks
		for i := range orders {
			o := &orders[i]
			gap := o.target - o.Cost
			if o.Kind == "deposit" || gap <= 0 || costOf(o, o.Lots+1)-o.Cost > left {
				continue
			}
			if best == -1 || gap > bestGap {
				best, bestGap = i, gap
			}
		}
		if best == -1 {
			break
		}
		left -= buy(&orders[best], 1)
	}
	// 3) Остаток — в фонд денежного рынка: сначала уже выбранный, если лот помещается, иначе
	// фонд каталога с самым дешёвым паем — чтобы деньги не простаивали.
	if idx := cheapestMoneyMarket(orders); idx >= 0 && left > 0 {
		left -= buy(&orders[idx], maxLots(&orders[idx], left))
	}
	if left > 0 {
		if q, ok := m.cheapestFund(snap, "money_market", left); ok {
			extra := fundOrder(q, 0, "Остаток после покупки целых лотов — в фонд денежного рынка с недорогим паем, чтобы деньги не простаивали.")
			extra.Class, extra.ClassTitle = "money_market", "Фонды денежного рынка"
			orders = mergeTargets(orders, []Order{extra})
			if idx := indexOf(orders, extra.SecID); idx >= 0 {
				left -= buy(&orders[idx], maxLots(&orders[idx], left))
			}
		}
	}

	for _, o := range orders {
		if o.Cost == 0 {
			continue // лот дороже доли — позиция не покупается
		}
		p.Orders = append(p.Orders, o)
		p.Invested += o.Cost
		// Класс, куда перенесён бюджет, тоже показывается в итогах.
		if !hasClass(p.Classes, o.Class) {
			p.Classes = append(p.Classes, ClassTotal{Class: o.Class, Title: o.ClassTitle})
		}
		for i := range p.Classes {
			if p.Classes[i].Class == o.Class {
				p.Classes[i].Actual += o.Cost
			}
		}
	}
	p.CashLeft = left
	if snap.Stale {
		p.Notes = append(p.Notes, "Биржа сейчас не ответила — показаны последние полученные цены.")
	}
	if left > 0 {
		p.Notes = append(p.Notes, "Остаток меньше цены одного лота — его можно добавить к следующему взносу.")
	}
	return p
}

func hasClass(cs []ClassTotal, code string) bool {
	for _, c := range cs {
		if c.Class == code {
			return true
		}
	}
	return false
}

// mergeTargets добавляет цели extra к уже существующим позициям с тем же тикером.
func mergeTargets(orders, extra []Order) []Order {
	for _, e := range extra {
		merged := false
		for i := range orders {
			if orders[i].Kind == e.Kind && orders[i].SecID == e.SecID {
				orders[i].target += e.target
				merged = true
				break
			}
		}
		if !merged {
			orders = append(orders, e)
		}
	}
	return orders
}

func cheapestMoneyMarket(orders []Order) int {
	idx := -1
	for i, o := range orders {
		if o.Class == "money_market" && o.Kind == "fund" && (idx == -1 || o.lotMicro < orders[idx].lotMicro) {
			idx = i
		}
	}
	return idx
}

// liquidFunds — торгуемые фонды класса по убыванию дневного оборота.
func (m *Market) liquidFunds(snap *market.Snapshot, class string) []market.Quote {
	var out []market.Quote
	for _, t := range m.Funds[class] {
		if q, ok := snap.Quotes[t]; ok && q.LotPriceKopecks() > 0 {
			out = append(out, q)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ValToday > out[j].ValToday })
	return out
}

// fundOrders — один или два фонда класса (разных управляющих компаний) поровну.
func (m *Market) fundOrders(snap *market.Snapshot, class string, target money.Kopecks) []Order {
	funds := m.liquidFunds(snap, class)
	if len(funds) == 0 {
		return nil
	}
	n := 1
	if target >= TwoFundsFrom && len(funds) >= 2 {
		n = 2
	}
	parts := split(target, n)
	out := make([]Order, 0, n)
	for i := 0; i < n; i++ {
		q := funds[i]
		reason := fmt.Sprintf("Самый ликвидный фонд класса: оборот за день %s.", rubShort(q.ValToday))
		if i == 1 {
			reason = "Второй фонд другой управляющей компании — снижает зависимость от одного управляющего."
		}
		out = append(out, fundOrder(q, parts[i], reason))
	}
	return out
}

func fundOrder(q market.Quote, target money.Kopecks, reason string) Order {
	return Order{Kind: "fund", SecID: q.SecID, Name: q.Name, LotSize: q.LotSize,
		LotPrice: money.Kopecks(q.LotPriceKopecks()), lotMicro: q.LotPriceMicro(), target: target, Reason: reason}
}

// stockOrders — индексный фонд; на крупную сумму — ещё и лидеры разных секторов индекса.
func (m *Market) stockOrders(snap *market.Snapshot, target money.Kopecks) []Order {
	funds := m.liquidFunds(snap, "stocks")
	if target < SharesFrom {
		return m.fundOrders(snap, "stocks", target)
	}
	leadersBudget := money.Kopecks(int64(target) * leadersPercent / 100)
	if len(funds) == 0 {
		leadersBudget = target
	}
	leaders := pickLeaders(snap, leadersBudget)
	if len(leaders) < 2 {
		return m.fundOrders(snap, "stocks", target)
	}
	var out []Order
	if len(funds) > 0 {
		out = append(out, fundOrder(funds[0], target-leadersBudget,
			"Основа доли акций — фонд на индекс: сразу десятки крупнейших компаний страны."))
	}
	var totalW int64
	for _, l := range leaders {
		totalW += int64(l.w.Percent)
	}
	var given money.Kopecks
	for i, l := range leaders {
		part := money.Kopecks(int64(leadersBudget) * int64(l.w.Percent) / totalW)
		if i == len(leaders)-1 {
			part = leadersBudget - given
		}
		given += part
		out = append(out, Order{Kind: "share", SecID: l.q.SecID, Name: l.q.Name, LotSize: l.q.LotSize,
			LotPrice: money.Kopecks(l.q.LotPriceKopecks()), lotMicro: l.q.LotPriceMicro(), Sector: l.sector, target: part,
			Reason: fmt.Sprintf("Крупнейшая бумага сектора «%s» в индексе Мосбиржи (вес %s %%). Одна бумага на сектор — чтобы не зависеть от одной отрасли.",
				l.sector, pct1(l.w.Percent))})
	}
	return out
}

type leader struct {
	q      market.Quote
	w      market.Weight
	sector string
}

// pickLeaders — по одной бумаге на сектор в порядке веса индекса, пока лот помещается в равную долю.
func pickLeaders(snap *market.Snapshot, budget money.Kopecks) []leader {
	per := int64(budget) / MaxLeaders
	used := map[string]bool{}
	var out []leader
	for _, w := range snap.Index {
		if len(out) == MaxLeaders {
			break
		}
		sector, ok := sectors[w.SecID]
		if !ok {
			sector = "Прочие: " + w.Name
		}
		q, ok := snap.Quotes[w.SecID]
		if used[sector] || !ok || q.LotPriceKopecks() <= 0 || q.LotPriceKopecks() > per {
			continue
		}
		used[sector] = true
		out = append(out, leader{q: q, w: w, sector: sector})
	}
	return out
}

// ofzOrders — «лесенка» ОФЗ-ПД с погашением до срока цели; на маленькую сумму — фонд ОФЗ.
func (m *Market) ofzOrders(snap *market.Snapshot, target money.Kopecks, months int, now time.Time) []Order {
	from := now.Add(minOFZMaturity)
	until := now.AddDate(0, months+6, 0)
	var eligible []market.Bond
	for _, b := range snap.Bonds {
		if b.Maturity.After(from) && !b.Maturity.After(until) && b.LotPriceKopecks() > 0 {
			eligible = append(eligible, b)
		}
	}
	if len(eligible) == 0 {
		// Срок цели ближе, чем погашение любой ОФЗ, или дальше самой длинной — ближайшая к сроку.
		goal := now.AddDate(0, months, 0)
		var best *market.Bond
		for i := range snap.Bonds {
			b := &snap.Bonds[i]
			if !b.Maturity.After(from) || b.LotPriceKopecks() <= 0 {
				continue
			}
			if best == nil || absDur(b.Maturity.Sub(goal)) < absDur(best.Maturity.Sub(goal)) {
				best = b
			}
		}
		if best != nil {
			eligible = []market.Bond{*best}
		}
	}
	if len(eligible) == 0 {
		return m.fundOrders(snap, "ofz", target)
	}
	maxLot := int64(0)
	for _, b := range eligible {
		if lp := b.LotPriceKopecks(); lp > maxLot {
			maxLot = lp
		}
	}
	n := int(int64(target) / (maxLot * minOFZLots))
	if n == 0 {
		if funds := m.fundOrders(snap, "ofz", target); len(funds) > 0 {
			for i := range funds {
				funds[i].Reason = "Сумма на ОФЗ меньше нескольких облигаций — удобнее фонд государственных облигаций."
			}
			return funds
		}
		n = 1
	}
	if n > MaxLadder {
		n = MaxLadder
	}
	if n > len(eligible) {
		n = len(eligible)
	}
	// Ступени равномерно по сроку; последняя — ближайшая к сроку цели.
	picked := make([]market.Bond, 0, n)
	for i := 0; i < n; i++ {
		j := len(eligible) - 1
		if n > 1 {
			j = (len(eligible) - 1) * (i + 1) / n
		}
		picked = append(picked, eligible[j])
	}
	parts := split(target, len(picked))
	out := make([]Order, 0, len(picked))
	for i, b := range picked {
		o := Order{Kind: "bond", SecID: b.SecID, Name: b.Name, LotSize: b.LotSize,
			LotPrice: money.Kopecks(b.LotPriceKopecks()), lotMicro: b.LotPriceMicro(), Maturity: b.Maturity.Format("2006-01-02"), target: parts[i]}
		if b.YieldPct > 0 {
			o.Yield = pct2(b.YieldPct)
		}
		if len(picked) > 1 {
			o.Reason = fmt.Sprintf("Ступень «лесенки» ОФЗ: погашение %s. Разные сроки погашения снижают риск изменения ставок.", b.Maturity.Format("02.01.2006"))
		} else {
			o.Reason = fmt.Sprintf("ОФЗ с погашением %s — ближе всего к сроку цели: сумму к погашению знаете заранее.", b.Maturity.Format("02.01.2006"))
		}
		out = append(out, o)
	}
	return out
}

func absDur(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}

// split делит сумму на n частей, остаток — первой.
func split(total money.Kopecks, n int) []money.Kopecks {
	out := make([]money.Kopecks, n)
	each := int64(total) / int64(n)
	for i := range out {
		out[i] = money.Kopecks(each)
	}
	out[0] += total - money.Kopecks(each*int64(n))
	return out
}

// pct1 / pct2 форматируют Micro-процент с 1/2 знаками (через запятую для текста, через точку для API).
func pct1(v market.Micro) string {
	tenths := (int64(v) + 50_000) / 100_000
	return strconv.FormatInt(tenths/10, 10) + "," + strconv.FormatInt(tenths%10, 10)
}

func pct2(v market.Micro) string {
	h := (int64(v) + 5_000) / 10_000
	return strconv.FormatInt(h/100, 10) + "." + fmt.Sprintf("%02d", h%100)
}

// rubShort — «1,5 млрд ₽», «764 млн ₽», «12 тыс. ₽».
func rubShort(v market.Micro) string {
	r := int64(v) / 1_000_000
	switch {
	case r >= 1_000_000_000:
		return strings.Replace(fmt.Sprintf("%.1f млрд ₽", float64(r)/1e9), ".", ",", 1)
	case r >= 1_000_000:
		return fmt.Sprintf("%d млн ₽", r/1_000_000)
	case r >= 1_000:
		return fmt.Sprintf("%d тыс. ₽", r/1_000)
	}
	return fmt.Sprintf("%d ₽", r)
}

func indexOf(orders []Order, secID string) int {
	for i, o := range orders {
		if o.SecID == secID && o.Kind == "fund" {
			return i
		}
	}
	return -1
}

// cheapestFund — торгуемый фонд класса с самым дешёвым лотом, который помещается в budget.
func (m *Market) cheapestFund(snap *market.Snapshot, class string, budget money.Kopecks) (market.Quote, bool) {
	var best market.Quote
	found := false
	for _, q := range m.liquidFunds(snap, class) {
		if q.LotPriceKopecks() > int64(budget) {
			continue
		}
		if !found || q.LotPriceMicro() < best.LotPriceMicro() {
			best, found = q, true
		}
	}
	return best, found
}
