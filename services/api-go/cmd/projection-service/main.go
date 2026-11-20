// Команда projection-service — расчётные сценарии через Rust Calculation Service (E9).
//
//	projection-service              запуск сервера
//	projection-service healthcheck  проверка /healthz локального процесса (для distroless-образа), exit 0/1
package main

import (
	"microinvest/api/internal/config"
	"microinvest/api/internal/svcrun"
)

func main() { svcrun.Main(config.ServiceProjection) }
