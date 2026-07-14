.PHONY: help dev local-up db-up db-down backend frontend docker-up docker-down migrate-up migrate-down demo-seed demo-ready demo-reset readiness health

-include .env

API_PORT ?= 8080
WEB_PORT ?= 3000
API_BASE_URL ?= http://localhost:$(API_PORT)

export API_PORT WEB_PORT POSTGRES_DB POSTGRES_USER POSTGRES_PASSWORD POSTGRES_HOST POSTGRES_PORT POSTGRES_SSLMODE
export POSTGRES_MAX_OPEN_CONNS POSTGRES_MAX_IDLE_CONNS POSTGRES_MAX_IDLE_TIME
export APP_NAME APP_ENV LOG_LEVEL API_READ_TIMEOUT API_WRITE_TIMEOUT API_SHUTDOWN_TIMEOUT CORS_ALLOWED_ORIGINS JWT_SECRET JWT_EXPIRY
export SECURITY_CSP SECURITY_X_FRAME_OPTIONS SECURITY_X_CONTENT_TYPE_OPTIONS SECURITY_REFERRER_POLICY SECURITY_X_XSS_PROTECTION
export RATE_LIMIT_ENABLED RATE_LIMIT_WINDOW RATE_LIMIT_DEFAULT RATE_LIMIT_AUTH RATE_LIMIT_WRITE RATE_LIMIT_ADMIN
export DEMO_ADMIN_EMAIL DEMO_ADMIN_PASSWORD DEMO_CUSTOMER_EMAIL DEMO_CUSTOMER_PASSWORD DEMO_TRADIE_EMAIL DEMO_TRADIE_PASSWORD

help:
	@echo "Available targets:"
	@echo "  make db-up         # Start only postgres in docker"
	@echo "  make db-down       # Stop postgres container"
	@echo "  make migrate-up    # Apply database migrations"
	@echo "  make migrate-down  # Rollback database migrations"
	@echo "  make demo-seed     # Seed demo users and sample data"
	@echo "  make demo-ready    # migrate-up + demo-seed"
	@echo "  make demo-reset    # Full reset: migrate-down + migrate-up + demo-seed"
	@echo "  make readiness     # Full Step 19 readiness checks"
	@echo "  make backend       # Run backend locally"
	@echo "  make frontend      # Run frontend locally"
	@echo "  make health        # Check backend health endpoint"
	@echo "  make docker-up     # Start full stack in docker"
	@echo "  make docker-down   # Stop docker stack"

dev: docker-up

local-up: db-up migrate-up

db-up:
	docker compose up -d postgres

db-down:
	docker compose stop postgres

backend:
	cd backend && go run ./cmd/server

frontend:
	cd frontend && NEXT_PUBLIC_API_BASE_URL=$(API_BASE_URL) npm run dev -- --port $(WEB_PORT)

docker-up:
	docker compose up --build

docker-down:
	docker compose down --remove-orphans

migrate-up:
	cd backend && go run ./scripts/migrate -direction up

migrate-down:
	cd backend && go run ./scripts/migrate -direction down

demo-seed:
	cd backend && go run ./scripts/seed

demo-ready: migrate-up demo-seed

demo-reset: migrate-down migrate-up demo-seed

readiness:
	./scripts/mvp-readiness.sh

health:
	curl -fsS http://localhost:$(API_PORT)/health
