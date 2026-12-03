DSN="host=localhost port=5432 user=postgres password=password dbname=concurrency sslmode=disable timezone=UTC connect_timeout=5"

.PHONY: docker-start docker-stop dev-run dev-start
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
	@env DSN=${DSN} go run ./cmd/api

dev-start: docker-start
	$(MAKE) dev-run

