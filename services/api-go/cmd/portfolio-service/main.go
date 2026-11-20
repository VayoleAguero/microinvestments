// Команда portfolio-service — цели, портфель, виртуальные взносы, «Куда вложить» (MOEX ISS) (E9).
//
//	portfolio-service              запуск сервера
//	portfolio-service healthcheck  проверка /healthz локального процесса (для distroless-образа), exit 0/1
package main

import (
	"microinvest/api/internal/config"
	"microinvest/api/internal/svcrun"
)

func main() { svcrun.Main(config.ServicePortfolio) }
