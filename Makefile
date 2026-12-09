# Для справки файл .env не требуется. Цели joint-* читают .env через Compose.
# Без явной цели make по-прежнему запускает env-up.
ifneq ($(filter-out help joint-up joint-down,$(or $(MAKECMDGOALS),env-up)),)
include .env
endif

export PROJECT_ROOT=${shell pwd}

.PHONY: env-up env-down env-cleanup env-port-forward env-port-close redis-up redis-down migrate-create migrate-up migrate-down migrate-action migrate-version migrate-force test-db-up test-db-down migrate-cycle-test migrate-action-test logs-cleanup project-run progress-deploy progress-undeploy swagger-gen ps make-memprofile tool-pprof tool-trace cover test help

env-up: ## Запустить PostgreSQL в Docker в фоновом режиме.
	@docker compose up -d project-postgres

env-down: ## Остановить и удалить контейнер PostgreSQL.
	@docker compose down project-postgres

env-cleanup: ## После подтверждения остановить окружение и удалить out/pgdata (данные БД).
	@read -p "Очистить все volume файлы окружения? Опастность утери данных. [y/N]: " ans; \
	if [ "$$ans" = "y" ]; then \
		docker compose down project-postgres port-forwarder && \
		sudo rm -rf ${PROJECT_ROOT}/out/pgdata && \
		echo "Файлы окружения очищены"; \
	else \
		echo "Очистка окружения отменена"; \
	fi

env-port-forward: ## Запустить контейнер перенаправления порта.
	@docker compose up -d port-forwarder

env-port-close: ## Остановить и удалить контейнер перенаправления порта.
	@docker compose down port-forwarder

redis-up: ## Запустить Redis в Docker в фоновом режиме.
	@docker compose up -d project-redis

redis-down: ## Остановить и удалить контейнер Redis.
	@docker compose down project-redis

migrate-create: ## Создать пару SQL-миграций: make migrate-create seq=init.
	@if [ -z "$(seq)" ]; then \
		echo "Отсутствует необходимый параметр seq. Пример: make migrate-create seq=init"; \
		exit 1; \
	fi; \
	docker compose run --rm --user "$$(id -u):$$(id -g)" project-postgres-migrate \
		create \
		-ext sql \
		-dir /migrations \
		-seq "$(seq)"

migrate-up: ## Применить все доступные миграции к основной БД.
	@make migrate-action action=up

migrate-down: ## Откатить все миграции основной БД; может удалить данные.
	@make migrate-action action=down

migrate-action: ## Выполнить команду мигратора основной БД: make migrate-action action='down 1'.
	@if [ -z "$(action)" ]; then \
		echo "Отсутствует необходимый параметр action. Пример: make migrate-action action='down 1'"; \
		exit 1; \
	fi; \
	docker compose run --rm project-postgres-migrate \
		-path /migrations \
		-database postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@project-postgres:5432/${POSTGRES_DB}?sslmode=disable \
		$(action)

migrate-version: ## Показать текущую версию миграций основной БД.
	@docker compose run --rm project-postgres-migrate \
		-path /migrations \
		-database "postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@project-postgres:5432/${POSTGRES_DB}?sslmode=disable" \
		version


migrate-force: ## Установить версию без выполнения SQL и снять dirty: make migrate-force seq=4.
	@if [ -z "$(seq)" ]; then \
		echo "Отсутствует необходимый параметр seq. Пример: make migrate-force seq=4"; \
		exit 1; \
	fi; \
	if ! printf '%s\n' "$(seq)" | grep -Eq '^[0-9]+$$'; then \
		echo "Версия должна содержать только цифры: seq=$(seq)"; \
		exit 1; \
	fi; \
	docker compose run --rm project-postgres-migrate \
		-path /migrations \
		-database "postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@project-postgres:5432/${POSTGRES_DB}?sslmode=disable" \
		force $(seq)

test-db-up: ## Запустить отдельный PostgreSQL для тестов на порту 5433.
	@docker run -d --name test-postgres \
		-e POSTGRES_DB=test \
		-e POSTGRES_USER=test \
		-e POSTGRES_PASSWORD=test \
		-p 5433:5432 \
		postgres:16-alpine

test-db-down: ## Принудительно удалить контейнер тестового PostgreSQL.
	@docker rm -f test-postgres

migrate-cycle-test: ## Проверить цикл up → down → up на тестовой БД; удаляет её данные.
	@make migrate-action-test action=up POSTGRES_USER=test POSTGRES_PASSWORD=test POSTGRES_DB=test && \
	make migrate-action-test action=down POSTGRES_USER=test POSTGRES_PASSWORD=test POSTGRES_DB=test && \
	make migrate-action-test action=up POSTGRES_USER=test POSTGRES_PASSWORD=test POSTGRES_DB=test

migrate-action-test: ## Выполнить команду мигратора тестовой БД: make migrate-action-test action=up POSTGRES_USER=test POSTGRES_PASSWORD=test POSTGRES_DB=test.
	@if [ -z "$(action)" ]; then \
		echo "Отсутствует необходимый параметр action. Пример: make migrate-action action='down 1'"; \
		exit 1; \
	fi; \
	docker compose run --rm project-postgres-migrate \
		-path /migrations \
		-database postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@host.docker.internal:5433/${POSTGRES_DB}?sslmode=disable \
		$(action)

logs-cleanup: ## После подтверждения удалить каталог out/logs.
	@read -p "Очистить все log файлы? Опастность утери логов. [y/N]: " ans; \
	if [ "$$ans" = "y" ]; then \
		sudo rm -rf ${PROJECT_ROOT}/out/logs && \
		echo "Файлы логов очищены"; \
	else \
		echo "Очистка логов отменена"; \
	fi

project-run: ## Запустить приложение через go run с подключением к PostgreSQL на localhost.
	@export LOGGER_FOLDER=${PROJECT_ROOT}/out/logs && \
	export POSTGRES_HOST=localhost && \
	go run ${PROJECT_ROOT}/cmd/learning_progress/main.go

progress-deploy: ## Собрать образ и запустить контейнер приложения progress.
	@docker compose up -d --build progress

progress-undeploy: ## Остановить и удалить контейнер приложения progress.
	@docker compose down progress

swagger-gen: ## Сгенерировать Swagger-документацию в каталоге docs.
	@docker compose run --rm swagger \
		init \
		-g cmd/learning_progress/main.go \
		-o docs \
		--parseInternal \
		--parseDependency 

ps: ## Показать состояние сервисов Docker Compose.
	@docker compose ps

make-memprofile: ## Запустить бенчмарки и сохранить профиль памяти: make make-memprofile action=mem_profile.
	@if [ -z "$(action)" ]; then \
		echo "Отсутствует необходимый параметр action. Пример: make make-memprofile action='mem_profile'"; \
		exit 1; \
	fi; \
	go test -bench . -benchmem -memprofile=$(action).pprof

tool-pprof: ## Открыть профиль памяти в pprof: make tool-pprof action=mem_profile.
	@if [ -z "$(action)" ]; then \
		echo "Отсутствует необходимый параметр action. Пример: make tool-pprof action='mem_profile'"; \
		exit 1; \
	fi; \
	go tool pprof $(action).pprof

tool-trace: ## Открыть ранее записанную трассировку: make tool-trace action=trace_old.
	@if [ -z "$(action)" ]; then \
		echo "Отсутствует необходимый параметр action. Пример: make tool-trace action='trace_old'"; \
		exit 1; \
	fi; \
	go tool trace $(action).log

cover: ## Запустить короткие тесты с race detector и создать coverage.html.
	@go test -short -count=1 -race -coverprofile=coverage.out ./...; \
	go tool cover -html=coverage.out -o coverage.html; \
	rm coverage.out

test: ## Запустить все тесты с race detector.
	@go test -race ./...

help: ## Показать команды Makefile и пояснения к ним.
	@awk 'BEGIN { FS = ":.*## " } /^[a-zA-Z0-9_-]+:.*## / { printf "  %-22s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

# Коммит тега api/lessonspb/v0.2.0, используемого в go.mod.
LESSONS_JOINT_COMMIT := 583ab6e6a1758c02428c190d5e568416d5b2a3fd

.PHONY: joint-up joint-down

joint-up: ## Собрать и запустить progress и Lessons в общем Compose.
	@set -eu; \
	workdir=$$(mktemp -d); \
	trap 'rm -rf "$$workdir"' EXIT; \
	mkdir "$$workdir/source"; \
	printf 'Fetching Lessons at %s\n' "$(LESSONS_JOINT_COMMIT)"; \
	git -C "$$workdir" init --quiet; \
	git -C "$$workdir" fetch --quiet --depth=1 git@github.com:diekinari/lessons.git "$(LESSONS_JOINT_COMMIT)"; \
	git -C "$$workdir" archive --format=tar --output="$$workdir/lessons.tar" FETCH_HEAD; \
	tar -xf "$$workdir/lessons.tar" -C "$$workdir/source"; \
	LESSONS_BUILD_CONTEXT="$$workdir/source" docker compose --env-file .env -f docker-compose.joint.yaml up -d --build --wait

joint-down: ## Остановить совместное окружение Docker Compose.
	@docker compose --env-file .env -f docker-compose.joint.yaml down
