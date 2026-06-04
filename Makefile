BIN ?= server
SERVICE ?= auth

.PHONY: up down reset auth github linear web migrate-diff migrate-apply migrate-status

up:
	docker compose -f infra/docker/compose.yaml up -d

down:
	docker compose -f infra/docker/compose.yaml down

reset:
	docker compose -f infra/docker/compose.yaml down -v
	docker compose -f infra/docker/compose.yaml up -d

auth:
	SERVICE=auth BIN=server air

github:
	SERVICE=integrations/github BIN=server air

linear:
	SERVICE=integrations/linear BIN=server air

web:
	cd apps/web && npm run dev

migrate-diff:
	cd services/$(SERVICE) && atlas migrate diff $(NAME) --env local

migrate-apply:
	cd services/$(SERVICE) && atlas migrate apply --env local

migrate-status:
	cd services/$(SERVICE) && atlas migrate status --env local
