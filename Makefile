COMPOSE   = docker compose
GO_IMAGE  = golang:1.23-alpine
WORK_DIR  = $(CURDIR)
ENV_FLAG  = $(if $(wildcard .env),--env-file .env,)

up:
	@$(COMPOSE) up -d --build

down:
	@$(COMPOSE) down

restart:
	@$(COMPOSE) restart

build:
	@$(COMPOSE) build

logs:
	@$(COMPOSE) logs -f --tail=100

ps:
	@$(COMPOSE) ps

test:
	@docker run --rm $(ENV_FLAG) -v "$(WORK_DIR):/src" -w /src $(GO_IMAGE) go test -v ./tests/...

vet:
	@docker run --rm -v "$(WORK_DIR):/src" -w /src $(GO_IMAGE) go vet ./...

check: vet test

.PHONY: up down restart build logs ps test vet check
