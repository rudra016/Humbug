.PHONY: help setup env-link dev dev-down dev-status dev-restart dev-logs db-up db-down migrate api worker web sqlc test check golden golden-triage build board

help: ## List targets
	@grep -E '^[a-z-]+:.*##' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-10s %s\n", $$1, $$2}'

setup: env-link ## First-time setup: install JS deps and link .env
	npm install

env-link: ## Create .env from the example (if missing) and link it into apps/web
	@test -f .env || (cp .env.example .env && echo "created .env from .env.example")
	@ln -sfn ../../.env apps/web/.env.local

dev: ## Start the whole stack in the background (db, migrate, api, worker, web)
	scripts/dev.sh up

dev-down: ## Stop api, worker and web
	scripts/dev.sh down

dev-status: ## Show what is running, with health checks (safe for any agent)
	scripts/dev.sh status

dev-restart: ## Restart one service on its own port: make dev-restart s=api
	scripts/dev.sh restart $(s)

dev-logs: ## Tail a service log: make dev-logs s=api
	scripts/dev.sh logs $(s)

board: ## Open the Backlog.md task board in the browser (:6420)
	npx --no-install backlog browser

db-up: ## Start local Postgres (port 54320)
	docker compose up -d --wait

db-down: ## Stop local Postgres
	docker compose down

migrate: ## Apply River + app migrations (uses DATABASE_URL_UNPOOLED)
	cd apps/api && go run ./cmd/migrate

api: ## Run the Go API on :8080 in the foreground (prefer make dev)
	cd apps/api && go run ./cmd/api

worker: ## Run the River worker
	cd apps/api && go run ./cmd/worker

web: ## Run the Next.js app on :3000
	npm run dev:web

sqlc: ## Regenerate typed queries from internal/store/queries
	cd apps/api && docker run --rm -v "$$PWD:/src" -w /src sqlc/sqlc:1.31.1 generate

golden: ## Validators vs the hand-labelled golden set on a real model (key in env; HUMBUG_GOLDEN_MODEL=anthropic/claude-sonnet-5-5)
	go test -tags golden -count=1 -v -run TestGolden ./packages/core/validate/

golden-triage: ## Triage vs its hand-labelled golden set on a real model (key in env; HUMBUG_GOLDEN_MODEL=openai/gpt-4.1-mini, HUMBUG_GOLDEN_RUNS=3)
	go test -tags golden -count=1 -v -run TestGoldenTriage ./packages/core/triage/

check: ## All checks: Go vet/build/test, web typecheck and lint (safe while servers run)
	cd apps/api && go vet ./... && go build ./... && go test ./...
	cd apps/runner && go vet ./... && go build -o /dev/null ./... && go test ./...
	go vet ./packages/... && go test ./packages/...
	npx --no-install tsc --noEmit -p apps/web
	npm run lint:web

test: ## Go tests (DB tests skip when no database is reachable)
	cd apps/api && go test ./...
	cd apps/runner && go test ./...
	go test ./packages/...

build: ## Build everything
	cd apps/api && go build ./...
	cd apps/runner && go build -o /dev/null ./...
	npm run build:web
