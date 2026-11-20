# Multi-stage сборка одного Go-сервиса (E9): статический бинарник (CGO_ENABLED=0) в distroless
# non-root образе. Какой сервис собрать — аргумент SERVICE (каталог cmd/<SERVICE>):
#   gateway | auth-service | portfolio-service | projection-service | learning-service
# Слой модулей общий для всех пяти образов, кэш компиляции — cache mount, поэтому пять образов
# собираются почти как один.
FROM golang:1.27.4-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
ARG SERVICE
RUN case "$SERVICE" in \
      gateway|auth-service|portfolio-service|projection-service|learning-service) ;; \
      *) echo "build-arg SERVICE is required: gateway|auth-service|portfolio-service|projection-service|learning-service" >&2; exit 1 ;; \
    esac
COPY cmd ./cmd
COPY internal ./internal
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/service ./cmd/$SERVICE

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=build /out/service /app/service
USER nonroot:nonroot
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --retries=5 CMD ["/app/service", "healthcheck"]
ENTRYPOINT ["/app/service"]
