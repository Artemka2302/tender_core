ifneq (,$(wildcard ./.env))
include .env
export
endif

PARSER_DIR := ../Tender_Parcer_Doc
CORE_CONTAINER := tender-core
PARSER_NETWORK := tender-document-parser_default

.PHONY: run dev up down restart status logs check-env parser-up parser-down test build check docker-build docker-run

run:
	go run ./cmd/api

dev: parser-up run

check-env:
	@test -f .env || (echo "Файл .env не найден. Выполните: cp .env.example .env" && exit 1)

up: check-env parser-up docker-build
	@docker rm -f $(CORE_CONTAINER) >/dev/null 2>&1 || true
	docker run -d \
		--name $(CORE_CONTAINER) \
		--restart unless-stopped \
		--network $(PARSER_NETWORK) \
		-p 8081:8081 \
		--env-file .env \
		-e PARSER_BASE_URL=http://api:8080 \
		tender-core:local
	@echo "Go API: http://localhost:8081"
	@echo "Parser API: http://localhost:8080"

down:
	@docker rm -f $(CORE_CONTAINER) >/dev/null 2>&1 || true
	docker compose -f $(PARSER_DIR)/docker-compose.yml down

restart: down up

status:
	@echo "Go core:"
	@docker ps --filter name=$(CORE_CONTAINER) --format 'table {{.Names}}\t{{.Status}}\t{{.Ports}}'
	@echo "Parser:"
	@docker compose -f $(PARSER_DIR)/docker-compose.yml ps

logs:
	@echo "===== Go core ====="
	@docker logs --tail 100 $(CORE_CONTAINER) 2>&1 || true
	@echo "===== Parser ====="
	@docker compose -f $(PARSER_DIR)/docker-compose.yml logs --tail 100 api worker

parser-up:
	docker compose -f $(PARSER_DIR)/docker-compose.yml up -d

parser-down:
	docker compose -f $(PARSER_DIR)/docker-compose.yml down

test:
	go test ./...

build:
	mkdir -p bin
	go build -o bin/tender-core ./cmd/api

check:
	go test ./...
	go vet ./...

docker-build:
	docker build -t tender-core:local .

docker-run:
	docker run --rm -p 8081:8081 --env-file .env -e PARSER_BASE_URL=http://host.docker.internal:8080 tender-core:local
