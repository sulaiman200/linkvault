.PHONY: dev up down logs test lint

dev:         ## Start full stack in dev mode
	docker compose -f docker-compose.yml -f docker-compose.dev.yml up --build

up:          ## Start full stack (production-like)
	docker compose up --build -d

down:        ## Stop all services
	docker compose down

logs:        ## Tail API logs
	docker compose logs -f api

test:        ## Run Go tests
	cd backend && go test ./... -v -race -cover

lint:        ## Run Go linter
	cd backend && golangci-lint run ./...

migrate:     ## Apply migrations manually
	docker compose exec postgres psql -U linkvault -d linkvault -f /docker-entrypoint-initdb.d/001_init.sql