SHELL := C:/Program Files/Git/bin/bash.exe
#cd "D:/1Education/Git Hub/golang-online-market"
# команды работают через него
export MSYS_NO_PATHCONV=1
# запрет на автоматическое изменение путей, например для migrations, чтобы данные точно попали в докер

env-up:
	docker compose up -d postgres

# откючение бд с сохранением данных
env-down:
	docker compose down postgres

# полное удаление базы и данных
env-cleanup:
	@read -p "WARNING: This will delete ALL database data! Continue? [y/n]: " ans; \
	if [ "$$ans" = "y" ]; then \
		docker compose down postgres && \
		docker compose down -v && \
		echo "Environment cleaned up successfully"; \
	else \
		echo "Cleanup cancelled"; \
	fi

# создание пустых миграций(sql таблиц)
migrate-create:
	@if [ -z "$(seq)" ]; then \
		echo "Error: 'seq' parameter is missing. Example: make migrate-create seq=init"; \
		exit 1; \
	fi; \
	docker compose run --rm postgres-migrate \
		create \
		-ext sql \
		-dir /migrations \
		-seq "$(seq)"

# здесь уже само создание таблиц
migrate-up:
	make migrate-action action=up

# откат данных или же просто удаление таблиц
migrate-down:
	make migrate-action action=down

migrate-action:
	@if [ -z "$(action)" ]; then \
		echo "Error: 'action' parameter is missing. Example: make migrate-action action=up"; \
		exit 1; \
	fi; \
	docker compose run --rm postgres-migrate \
		-path /migrations \
		-database "postgres://postgres:postgres@postgres:5432/market?sslmode=disable" \
		"$(action)"


app-docker-full:
	make env-up
	make migrate-up
	docker compose up app

app-docker-up:
	docker compose up app

app-docker-down:
	docker compose down

app-docker-clean:
	docker compose down -v

front-up:
	docker compose up frontend