// Команда auth-service — регистрация, вход, профиль (таблица users) (E9).
//
//	auth-service              запуск сервера
//	auth-service healthcheck  проверка /healthz локального процесса (для distroless-образа), exit 0/1
package main

import (
	"microinvest/api/internal/config"
	"microinvest/api/internal/svcrun"
)

func main() { svcrun.Main(config.ServiceAuth) }
