// Package market — котировки Московской биржи через открытый API MOEX ISS (доработка E8).
//
// Используются три запроса без ключа:
//   - веса индекса Мосбиржи: /statistics/engines/stock/markets/index/analytics/IMOEX.json;
//   - акции и биржевые фонды режима TQBR (с 2026 года фонды торгуются в TQBR): цена, лот, оборот;
//   - ОФЗ режима TQOB: цена в % номинала, НКД, номинал, дата погашения, доходность.
//
// Числа разбираются из JSON как десятичные строки в целые «микрорубли» (1e-6), без float.
// Снимок кэшируется на TTL; если биржа недоступна, отдаётся последний снимок не старше MaxStale.
// Данные ISS без подписки — с задержкой до 15 минут; для учебного подбора этого достаточно.
package market

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"
)

// Тайминги.
const (
	RequestTimeout = 4 * time.Second
	TTL            = 10 * time.Minute
	MaxStale       = 24 * time.Hour
	maxBody        = 4 << 20
)

// ErrUnavailable — биржевые данные недоступны и в кэше нет пригодного снимка.
var ErrUnavailable = errors.New("market data unavailable")

// Micro — значение в миллионных долях (рубля или процента).
type Micro int64

// Quote — акция или пай биржевого фонда (TQBR).
type Quote struct {
	SecID    string
	Name     string // полное название (SECNAME)
	LotSize  int64
	Price    Micro // последняя цена, иначе цена закрытия прошлого дня
	ValToday Micro // оборот за день в рублях — мера ликвидности
}

// Bond — ОФЗ (TQOB).
type Bond struct {
	SecID        string
	Name         string
	LotSize      int64
	FaceValue    Micro // номинал, руб.
	PricePercent Micro // цена в % от номинала
	Accrued      Micro // НКД, руб.
	CouponPct    Micro
	YieldPct     Micro // доходность к погашению; 0 — нет данных
	Maturity     time.Time
}

// LotPriceMicro — стоимость одного лота с НКД в микрорублях.
func (b Bond) LotPriceMicro() int64 {
	perBond := int64(b.FaceValue)*int64(b.PricePercent)/100_000_000 + int64(b.Accrued)
	return perBond * b.LotSize
}

// LotPriceKopecks — стоимость одного лота с НКД в копейках (округление половины вверх).
func (b Bond) LotPriceKopecks() int64 { return RoundMicroToKopecks(b.LotPriceMicro()) }

// LotPriceMicro — стоимость одного лота в микрорублях.
func (q Quote) LotPriceMicro() int64 { return int64(q.Price) * q.LotSize }

// LotPriceKopecks — стоимость одного лота в копейках.
func (q Quote) LotPriceKopecks() int64 { return RoundMicroToKopecks(q.LotPriceMicro()) }

// RoundMicroToKopecks округляет микрорубли до копеек (половина — вверх).
func RoundMicroToKopecks(m int64) int64 { return (m + 5_000) / 10_000 }

// Weight — бумага индекса и её вес в процентах.
type Weight struct {
	SecID   string
	Name    string
	Percent Micro
}

// Snapshot — согласованный набор данных на момент FetchedAt.
type Snapshot struct {
	Quotes    map[string]Quote
	Bonds     []Bond
	Index     []Weight // по убыванию веса
	FetchedAt time.Time
	Stale     bool // биржа не ответила, отдан прошлый снимок
}

// Client — клиент MOEX ISS с кэшем снимка.
type Client struct {
	base    string
	http    *http.Client
	now     func() time.Time
	tickers []string // фонды, которые нужно котировать всегда

	mu     sync.Mutex
	cached *Snapshot
}

// NewClient создаёт клиента. tickers — биржевые фонды из справочника (котируются всегда).
func NewClient(baseURL string, tickers []string) *Client {
	return &Client{
		base:    strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: RequestTimeout},
		now:     time.Now,
		tickers: tickers,
	}
}

// SetClock подменяет часы (тесты).
func (c *Client) SetClock(now func() time.Time) { c.now = now }

// Snapshot возвращает свежий снимок, обновляя его не чаще раза в TTL.
// Обновление выполняется под мьютексом: параллельные запросы ждут один поход на биржу.
func (c *Client) Snapshot(ctx context.Context) (*Snapshot, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	if c.cached != nil && now.Sub(c.cached.FetchedAt) < TTL {
		return c.cached, nil
	}
	s, err := c.fetch(ctx)
	if err != nil {
		if c.cached != nil && now.Sub(c.cached.FetchedAt) < MaxStale {
			stale := *c.cached
			stale.Stale = true
			return &stale, nil
		}
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	c.cached = s
	return s, nil
}

func (c *Client) fetch(ctx context.Context) (*Snapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*RequestTimeout)
	defer cancel()

	index, err := c.indexWeights(ctx)
	if err != nil {
		return nil, fmt.Errorf("index: %w", err)
	}
	want := map[string]bool{}
	for _, t := range c.tickers {
		want[t] = true
	}
	for _, w := range index {
		want[w.SecID] = true
	}
	list := make([]string, 0, len(want))
	for t := range want {
		list = append(list, t)
	}
	sort.Strings(list)
	quotes, err := c.quotes(ctx, list)
	if err != nil {
		return nil, fmt.Errorf("quotes: %w", err)
	}
	bonds, err := c.ofz(ctx)
	if err != nil {
		return nil, fmt.Errorf("ofz: %w", err)
	}
	return &Snapshot{Quotes: quotes, Bonds: bonds, Index: index, FetchedAt: c.now()}, nil
}

// table — блок ISS {"columns": [...], "data": [[...]]}.
type table struct {
	Columns []string            `json:"columns"`
	Data    [][]json.RawMessage `json:"data"`
}

// rows превращает строки таблицы в map колонка → сырое значение.
func (t table) rows() []map[string]json.RawMessage {
	out := make([]map[string]json.RawMessage, 0, len(t.Data))
	for _, d := range t.Data {
		if len(d) != len(t.Columns) {
			continue
		}
		r := make(map[string]json.RawMessage, len(d))
		for i, col := range t.Columns {
			r[col] = d[i]
		}
		out = append(out, r)
	}
	return out
}

func (c *Client) get(ctx context.Context, path string, q url.Values, dst any) error {
	q.Set("iss.meta", "off")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+path+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "microinvest-edu/1.0")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, maxBody)).Decode(dst)
}

func (c *Client) indexWeights(ctx context.Context) ([]Weight, error) {
	var body struct {
		Analytics table `json:"analytics"`
	}
	q := url.Values{"iss.only": {"analytics"}, "limit": {"100"}}
	if err := c.get(ctx, "/statistics/engines/stock/markets/index/analytics/IMOEX.json", q, &body); err != nil {
		return nil, err
	}
	var out []Weight
	for _, r := range body.Analytics.rows() {
		id, w := str(r["secids"]), micro(r["weight"])
		if id == "" || w <= 0 {
			continue
		}
		out = append(out, Weight{SecID: id, Name: str(r["shortnames"]), Percent: w})
	}
	if len(out) == 0 {
		return nil, errors.New("empty index")
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Percent > out[j].Percent })
	return out, nil
}

func (c *Client) quotes(ctx context.Context, secids []string) (map[string]Quote, error) {
	var body struct {
		Securities table `json:"securities"`
		Marketdata table `json:"marketdata"`
	}
	q := url.Values{
		"iss.only":           {"securities,marketdata"},
		"securities":         {strings.Join(secids, ",")},
		"securities.columns": {"SECID,SECNAME,SHORTNAME,LOTSIZE,PREVPRICE,CURRENCYID"},
		"marketdata.columns": {"SECID,LAST,VALTODAY"},
	}
	if err := c.get(ctx, "/engines/stock/markets/shares/boards/TQBR/securities.json", q, &body); err != nil {
		return nil, err
	}
	md := map[string]map[string]json.RawMessage{}
	for _, r := range body.Marketdata.rows() {
		md[str(r["SECID"])] = r
	}
	out := map[string]Quote{}
	for _, r := range body.Securities.rows() {
		id := str(r["SECID"])
		if cur := str(r["CURRENCYID"]); cur != "SUR" && cur != "RUB" {
			continue
		}
		price := micro(md[id]["LAST"])
		if price <= 0 {
			price = micro(r["PREVPRICE"])
		}
		lot := int64(micro(r["LOTSIZE"]) / 1_000_000)
		if id == "" || price <= 0 || lot <= 0 {
			continue
		}
		name := str(r["SECNAME"])
		if name == "" {
			name = str(r["SHORTNAME"])
		}
		out[id] = Quote{SecID: id, Name: name, LotSize: lot, Price: price, ValToday: micro(md[id]["VALTODAY"])}
	}
	if len(out) == 0 {
		return nil, errors.New("no quotes")
	}
	return out, nil
}

func (c *Client) ofz(ctx context.Context) ([]Bond, error) {
	var body struct {
		Securities table `json:"securities"`
		Marketdata table `json:"marketdata"`
	}
	q := url.Values{
		"iss.only":           {"securities,marketdata"},
		"securities.columns": {"SECID,SHORTNAME,LOTSIZE,FACEVALUE,FACEUNIT,PREVPRICE,ACCRUEDINT,MATDATE,COUPONPERCENT"},
		"marketdata.columns": {"SECID,LAST,YIELD"},
	}
	if err := c.get(ctx, "/engines/stock/markets/bonds/boards/TQOB/securities.json", q, &body); err != nil {
		return nil, err
	}
	md := map[string]map[string]json.RawMessage{}
	for _, r := range body.Marketdata.rows() {
		md[str(r["SECID"])] = r
	}
	var out []Bond
	for _, r := range body.Securities.rows() {
		id := str(r["SECID"])
		// Только рублёвые ОФЗ с постоянным купоном (ОФЗ-ПД, серия 26xxx).
		if !strings.HasPrefix(id, "SU26") || str(r["FACEUNIT"]) != "SUR" {
			continue
		}
		mat, err := time.Parse("2006-01-02", str(r["MATDATE"]))
		if err != nil {
			continue
		}
		price := micro(md[id]["LAST"])
		if price <= 0 {
			price = micro(r["PREVPRICE"])
		}
		lot := int64(micro(r["LOTSIZE"]) / 1_000_000)
		face := micro(r["FACEVALUE"])
		if price <= 0 || lot <= 0 || face <= 0 {
			continue
		}
		out = append(out, Bond{
			SecID: id, Name: str(r["SHORTNAME"]), LotSize: lot, FaceValue: face,
			PricePercent: price, Accrued: micro(r["ACCRUEDINT"]), CouponPct: micro(r["COUPONPERCENT"]),
			YieldPct: micro(md[id]["YIELD"]), Maturity: mat,
		})
	}
	if len(out) == 0 {
		return nil, errors.New("no ofz")
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Maturity.Before(out[j].Maturity) })
	return out, nil
}

func str(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) != nil {
		return ""
	}
	return strings.TrimSpace(s)
}

// micro разбирает JSON-число (или null) в миллионные доли без float: "3845.10504" → 3845105040.
// Лишние знаки после 6-го отбрасываются с округлением половины вверх. null/ошибка → 0.
func micro(raw json.RawMessage) Micro {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" {
		return 0
	}
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	if strings.ContainsAny(s, "eE\"") {
		return 0
	}
	intPart, frac, _ := strings.Cut(s, ".")
	if intPart == "" || len(intPart) > 12 {
		return 0
	}
	var v int64
	for _, ch := range intPart {
		if ch < '0' || ch > '9' {
			return 0
		}
		v = v*10 + int64(ch-'0')
	}
	roundUp := false
	if len(frac) > 6 {
		roundUp = frac[6] >= '5'
		frac = frac[:6]
	}
	for len(frac) < 6 {
		frac += "0"
	}
	for _, ch := range frac {
		if ch < '0' || ch > '9' {
			return 0
		}
		v = v*10 + int64(ch-'0')
	}
	if roundUp {
		v++
	}
	if neg {
		v = -v
	}
	return Micro(v)
}
