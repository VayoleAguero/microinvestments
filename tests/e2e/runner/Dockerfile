# Раннер e2e в контейнере: Go + docker CLI/compose. Нужен, когда на хосте нельзя запускать
# собранные тестовые бинарники (Windows Smart App Control, риск R-02). Docker — через сокет хоста.
FROM docker:27.5.1-cli AS cli
FROM golang:1.27.4
COPY --from=cli /usr/local/bin/docker /usr/local/bin/docker
COPY --from=cli /usr/local/libexec/docker/cli-plugins/docker-compose /usr/local/libexec/docker/cli-plugins/docker-compose
