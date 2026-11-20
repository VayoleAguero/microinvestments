// Команда learning-service — курсы, уроки, попытки тестов, достижения (E9).
//
//	learning-service              запуск сервера
//	learning-service healthcheck  проверка /healthz локального процесса (для distroless-образа), exit 0/1
package main

import (
	"microinvest/api/internal/config"
	"microinvest/api/internal/svcrun"
)

func main() { svcrun.Main(config.ServiceLearning) }
