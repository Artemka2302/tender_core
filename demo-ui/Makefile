.PHONY: up down restart status logs open

up:
	docker compose up -d
	@echo "Демо: http://localhost:8082"

down:
	docker compose down

restart:
	docker compose restart

status:
	docker compose ps

logs:
	docker compose logs --tail 100

open:
	open http://localhost:8082
