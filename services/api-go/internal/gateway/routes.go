// Package gateway — API-шлюз (E9): единственная точка входа клиента в Go-часть.
//
// Шлюз не владеет данными и не ходит в PostgreSQL. Он:
//   - маршрутизирует /api/v1/* в микросервис-владелец по таблице Routes;
//   - отсекает неаутентифицированные запросы к закрытым маршрутам (JWT) до микросервиса;
//   - ограничивает частоту запросов с одного IP, размер тела и «грязные» пути;
//   - удаляет из запроса клиента внутренние заголовки и подписывает запрос ключом
//     конкретного сервиса (svcauth), передавая адрес клиента в подписанном заголовке;
//   - агрегирует /readyz всех сервисов.
package gateway

import (
	"strings"

	"microinvest/api/internal/config"
)

// Route — шаблон пути ServeMux (без метода) и сервис-владелец.
// Шаблон с «/» на конце покрывает поддерево (…/{id}, …/{id}/transactions).
type Route struct {
	Pattern string
	Service string
	// Public — маршрут без JWT (регистрация и вход); остальные шлюз проверяет сам.
	Public bool
}

// Routes — таблица маршрутизации. Методы проверяет сервис-владелец; неизвестный путь → 404 шлюза.
var Routes = []Route{
	{"/api/v1/auth/register", config.ServiceAuth, true},
	{"/api/v1/auth/login", config.ServiceAuth, true},
	{"/api/v1/me", config.ServiceAuth, false},

	{"/api/v1/goals", config.ServicePortfolio, false},
	{"/api/v1/goals/", config.ServicePortfolio, false},
	{"/api/v1/portfolios", config.ServicePortfolio, false},
	{"/api/v1/portfolios/", config.ServicePortfolio, false},
	{"/api/v1/investment-ideas", config.ServicePortfolio, false},
	{"/api/v1/investment-ideas/", config.ServicePortfolio, false},

	{"/api/v1/projections", config.ServiceProjection, false},

	{"/api/v1/learning/", config.ServiceLearning, false},
	{"/api/v1/achievements", config.ServiceLearning, false},
}

// Lookup возвращает маршрут для пути (по тем же правилам, что ServeMux) или false.
func Lookup(path string) (Route, bool) {
	best, found := Route{}, false
	for _, rt := range Routes {
		match := path == rt.Pattern ||
			(strings.HasSuffix(rt.Pattern, "/") && strings.HasPrefix(path, rt.Pattern))
		if match && len(rt.Pattern) > len(best.Pattern) {
			best, found = rt, true
		}
	}
	return best, found
}
