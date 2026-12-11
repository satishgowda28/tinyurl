DSN="host=localhost port=5432 user=postgres password=password dbname=tinyurl sslmode=disable timezone=UTC connect_timeout=5"
REDIS="localhost:6379"
PORT="8080"

DB_FOLDER=./db

.PHONY: docker-start docker-stop dev-run dev-start sql_gen db_migrate m_create
.DEFAULT_GOAL:= dev-start

docker-start:
	@echo "Starting Docker container"
	docker compose up -d --wait
	@echo "Docker Container up"

docker-stop:
	@echo "Stoping Docker container"
	docker compose down
	@echo "Stoped Docker Container"

dev-run:
	@echo "Starting Dev Go server..."
	@env DSN=${DSN} REDIS=${REDIS} PORT=${PORT} go run ./cmd/api

dev-start: docker-start
	$(MAKE) db_migrate
	$(MAKE) sql_gen
	$(MAKE) dev-run

sql_gen: 
	@echo "SQLC Generating"
	sqlc generate


db_migrate:
	@echo "DB Migrating"
	goose -dir ./db/migration postgres ${DSN} up

m_create:
	@echo "Creating a migration"
	goose -dir ${DB_FOLDER}/migration create ${name} sql




