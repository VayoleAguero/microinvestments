// Команда gateway — API-шлюз: единственный публичный вход в Go-часть (E9).
//
//	gateway              запуск сервера
//	gateway healthcheck  проверка /healthz локального процесса (для distroless-образа), exit 0/1
package main

import (
	"microinvest/api/internal/config"
	"microinvest/api/internal/svcrun"
)

func main() { svcrun.Main(config.ServiceGateway) }
