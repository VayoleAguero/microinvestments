# MicroInvest Edu — основные проверки. На Windows запускать из Git Bash (нужны bash, jq, docker).
# Go-тесты выполняются в контейнере golang (см. R-02: Smart App Control блокирует *.test.exe).

COMPOSE_TEST := docker compose -p microinvest-test -f compose.test.yaml
GO_IMAGE     := golang:1.27.4
GO_RUN       := MSYS_NO_PATHCONV=1 docker run --rm --network microinvest-test_default \
	-v "$(CURDIR):/repo" -v microinvest-gomod:/go/pkg/mod -v microinvest-gocache:/root/.cache/go-build \
	-e CGO_ENABLED=1 \
	-e TEST_DATABASE_URL=postgres://test:test_only_pw@postgres:5432/microinvest_test?sslmode=disable \
	-e TEST_CALCULATION_URL=http://calculation-rust:8081
# Unit-тесты и линтеры Go — без сети тестового стенда (стенд для них не нужен).
GO_RUN_UNIT  := MSYS_NO_PATHCONV=1 docker run --rm \
	-v "$(CURDIR):/repo" -v microinvest-gomod:/go/pkg/mod -v microinvest-gocache:/root/.cache/go-build \
	-e CGO_ENABLED=1
# Rust — тоже в контейнере: одинаково на любой ОС, и на Windows не мешает Smart App Control (R-02).
RUST_IMAGE   := rust:1.99.1-slim-bookworm
RUST_RUN     := MSYS_NO_PATHCONV=1 docker run --rm -v "$(CURDIR):/repo" \
	-v microinvest-cargo:/usr/local/cargo/registry -v microinvest-rust-target:/repo/services/calculation-rust/target \
	-w /repo/services/calculation-rust $(RUST_IMAGE)
NODE_IMAGE   := node:22.12.0-alpine

.PHONY: up up-dev down ps logs destroy-volumes \
	lint lint-contracts test-contract ci-local load-test test test-go test-rust test-flutter test-integration test-e2e test-e2e-docker smoke smoke-up acceptance \
	verify-no-secrets reset-test-db test-stand

# Go-часть (E9): шлюз и 4 микросервиса.
GO_SERVICES := gateway auth-service portfolio-service projection-service learning-service

# Production-like стенд: наружу опубликован только gateway:8080 (compose.yaml).
up:
	docker compose up --build -d --wait

# Разработка: дополнительно 127.0.0.1:5432 (PostgreSQL) и 127.0.0.1:8081 (Rust).
up-dev:
	docker compose -f compose.yaml -f compose.dev.yaml up --build -d --wait

# Остановка без удаления данных (том pgdata сохраняется).
down:
	docker compose down

ps:
	docker compose ps

logs:
	docker compose logs --no-color --tail=200 $(GO_SERVICES) calculation-rust

# Удаление тома с данными — только явно: make destroy-volumes CONFIRM=yes
destroy-volumes:
	@test "$(CONFIRM)" = "yes" || { echo "Удалит том pgdata со всеми данными. Повторите: make destroy-volumes CONFIRM=yes"; exit 1; }
	docker compose down -v

lint:
	$(GO_RUN_UNIT) -w /repo/services/api-go $(GO_IMAGE) sh -c 'test -z "$$(gofmt -l .)" && go vet ./... && go vet -tags=integration ./...'
	$(RUST_RUN) sh -c 'rustup component add rustfmt clippy >/dev/null 2>&1; cargo fmt --check && cargo clippy --all-targets -- -D warnings'
	cd mobile && dart format --output=none --set-exit-if-changed lib test integration_test test_driver && flutter analyze

# Контракты: линтер OpenAPI и проверка contracts/examples по JSON-схемам (без стенда).
lint-contracts:
	MSYS_NO_PATHCONV=1 docker run --rm -v "$(CURDIR):/repo" -w /repo $(NODE_IMAGE) npx --yes @redocly/cli@2.71.2 lint

test-contract:
	MSYS_NO_PATHCONV=1 docker run --rm -v "$(CURDIR):/repo" -v microinvest-gomod:/go/pkg/mod \
		-v microinvest-gocache:/root/.cache/go-build -w /repo/tests/contract $(GO_IMAGE) \
		sh -c 'test -z "$$(gofmt -l .)" && go vet ./... && go test -count=1 ./...'

# Те же проверки, что в .github/workflows/ci.yml, — локально (R-01: удалённого CI нет).
ci-local:
	bash scripts/ci-local.sh

test: test-go test-rust test-flutter

test-go:
	$(GO_RUN_UNIT) -w /repo/services/api-go $(GO_IMAGE) go test -race -count=1 ./...

test-rust:
	$(RUST_RUN) cargo test --locked

test-flutter:
	cd mobile && flutter test

# Одноразовый стенд: postgres на tmpfs + миграции и роли + Rust + шлюз и микросервисы (127.0.0.1:18080).
test-stand:
	$(COMPOSE_TEST) up -d --build --wait postgres calculation-rust $(GO_SERVICES)

test-integration: test-stand
	$(GO_RUN) -w /repo/services/api-go $(GO_IMAGE) go test -tags=integration -race -count=1 ./...

# Чёрный ящик по HTTP. Тесты останавливают/приостанавливают calculation-rust через docker,
# поэтому e2e запускаются на хосте (нужен Go); при блокировке *.test.exe — см. README.
test-e2e: test-stand
	cd tests/e2e && E2E_BASE_URL=http://127.0.0.1:18080 COMPOSE_PROJECT=microinvest-test \
		go test -tags=e2e -count=1 -v ./...

# То же в контейнере (Go + docker CLI, docker — через сокет хоста): обход R-02, когда на хосте
# блокируется запуск *.test.exe / link.exe (Windows Smart App Control).
test-e2e-docker: test-stand
	docker build -q -t microinvest-e2e-runner tests/e2e/runner >/dev/null
	MSYS_NO_PATHCONV=1 docker run --rm --network microinvest-test_edge \
		-v /var/run/docker.sock:/var/run/docker.sock -v "$(CURDIR):/repo" \
		-v microinvest-gomod:/go/pkg/mod -v microinvest-gocache:/root/.cache/go-build \
		-e E2E_BASE_URL=http://gateway:8080 -e COMPOSE_PROJECT=microinvest-test \
		-w /repo/tests/e2e microinvest-e2e-runner go test -tags=e2e -count=1 -v ./...

# smoke: по умолчанию тестовый стенд (make test-stand); основной стенд после make up — make smoke-up.
smoke:
	bash scripts/smoke.sh

smoke-up:
	API_BASE_URL=http://localhost:8080 bash scripts/smoke.sh

# Нагрузочный тест §16 (≈ 14 мин) на тестовом стенде: результаты в docs/performance/raw.
load-test: test-stand
	bash scripts/load_test.sh

acceptance:
	bash scripts/acceptance.sh

verify-no-secrets:
	bash scripts/verify-no-secrets.sh

reset-test-db:
	bash scripts/reset-test-db.sh

# ---------- Без Docker: PostgreSQL на хосте, Go и Rust — нативные процессы (scripts/local.sh) ----------
# Один раз: bash scripts/local.sh db-init (роли/БД; пароль суперпользователя — .env.pgsuper).
# -race нужен cgo (gcc в PATH); без gcc: make test-integration-local GO_RACE=
GO_RACE ?= -race
LOCAL_TEST_ENV := TEST_DATABASE_URL=postgres://test:test_only_pw@127.0.0.1:5432/microinvest_test?sslmode=disable \
	TEST_CALCULATION_URL=http://127.0.0.1:18081

.PHONY: local-build local-up local-down local-test-stand lint-local test-local test-go-local test-rust-local \
	test-integration-local test-e2e-local acceptance-local smoke-local

local-build:
	bash scripts/local.sh build

local-up: local-build
	bash scripts/local.sh up main

local-down:
	bash scripts/local.sh down all

# Аналог test-stand: БД microinvest_test пересоздаётся с нуля (как tmpfs в compose.test.yaml).
local-test-stand: local-build
	bash scripts/local.sh reset-test
	bash scripts/local.sh up test

lint-local:
	cd services/api-go && test -z "$$(gofmt -l .)" && go vet ./... && go vet -tags=integration ./...
	cd tests/e2e && test -z "$$(gofmt -l .)" && go vet -tags=e2e ./...
	cd services/calculation-rust && cargo fmt --check && cargo clippy --all-targets -- -D warnings
	cd mobile && dart format --output=none --set-exit-if-changed lib test integration_test test_driver && flutter analyze

test-local: test-go-local test-rust-local test-flutter

test-go-local:
	cd services/api-go && go test $(GO_RACE) -count=1 ./...

test-rust-local:
	cd services/calculation-rust && cargo test --locked

test-integration-local: local-test-stand
	cd services/api-go && $(LOCAL_TEST_ENV) go test -tags=integration $(GO_RACE) -p 1 -count=1 ./...

test-e2e-local: local-test-stand
	cd tests/e2e && E2E_STAND=local E2E_BASE_URL=http://127.0.0.1:18080 go test -tags=e2e -count=1 -v ./...

acceptance-local: local-test-stand
	STAND=local bash scripts/acceptance.sh

smoke-local:
	API_BASE_URL=http://127.0.0.1:8080 bash scripts/smoke.sh
