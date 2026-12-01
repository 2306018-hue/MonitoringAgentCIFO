.PHONY: dev dev-backend dev-frontend dev-ai dev-infra test lint build migrate-up migrate-down seed generate-types

dev-infra:
	docker compose -f infrastructure/local-testbed/docker-compose.yml up -d

dev-backend:
	cd apps/backend && go run cmd/server/main.go

dev-frontend:
	cd apps/frontend && npm run dev

dev-ai:
	cd apps/ai-service && uvicorn app.main:app --host 0.0.0.0 --port 8000 --reload

test:
	@echo "Running tests..."
	cd apps/backend && go test ./...
	cd apps/frontend && npm run test -- --run
	cd apps/ai-service && pytest

lint:
	@echo "Running linters..."
	cd apps/backend && golangci-lint run ./...
	cd apps/frontend && npm run lint
	cd apps/ai-service && ruff check .

build:
	@echo "Building services..."
	docker build -t cifo/backend:latest apps/backend
	docker build -t cifo/frontend:latest apps/frontend
	docker build -t cifo/ai-service:latest apps/ai-service

migrate-up:
	@echo "Running migrations..."
	@for f in $$(ls apps/backend/migrations/*.up.sql | sort); do \
		ver=$$(basename "$$f" .up.sql); \
		psql "$${DATABASE_DSN:-postgres://cifo_admin:cifo_secure_password@localhost:5432/cifo_db?sslmode=disable}" -v ON_ERROR_STOP=1 -c "CREATE TABLE IF NOT EXISTS schema_migrations (version VARCHAR(255) PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW());" >/dev/null; \
		applied=$$(psql "$${DATABASE_DSN:-postgres://cifo_admin:cifo_secure_password@localhost:5432/cifo_db?sslmode=disable}" -tAc "SELECT 1 FROM schema_migrations WHERE version='$$ver';"); \
		if [ "$$applied" != "1" ]; then \
			echo "Applying $$ver..."; \
			psql "$${DATABASE_DSN:-postgres://cifo_admin:cifo_secure_password@localhost:5432/cifo_db?sslmode=disable}" -v ON_ERROR_STOP=1 -f "$$f"; \
			psql "$${DATABASE_DSN:-postgres://cifo_admin:cifo_secure_password@localhost:5432/cifo_db?sslmode=disable}" -v ON_ERROR_STOP=1 -c "INSERT INTO schema_migrations (version) VALUES ('$$ver') ON CONFLICT DO NOTHING;"; \
		fi; \
	done

migrate-down:
	@echo "Reverting latest migration..."
	@latest=$$(psql "$${DATABASE_DSN:-postgres://cifo_admin:cifo_secure_password@localhost:5432/cifo_db?sslmode=disable}" -tAc "SELECT version FROM schema_migrations ORDER BY version DESC LIMIT 1;"); \
	if [ -n "$$latest" ] && [ -f "apps/backend/migrations/$$latest.down.sql" ]; then \
		echo "Reverting $$latest..."; \
		psql "$${DATABASE_DSN:-postgres://cifo_admin:cifo_secure_password@localhost:5432/cifo_db?sslmode=disable}" -v ON_ERROR_STOP=1 -f "apps/backend/migrations/$$latest.down.sql"; \
		psql "$${DATABASE_DSN:-postgres://cifo_admin:cifo_secure_password@localhost:5432/cifo_db?sslmode=disable}" -v ON_ERROR_STOP=1 -c "DELETE FROM schema_migrations WHERE version='$$latest';"; \
	else \
		echo "No migration to revert."; \
	fi

seed:
	@echo "Seeding initial config..."
	psql -h localhost -p 5432 -U cifo_admin -d cifo_db -f scripts/seed-data.sql

generate-types:
	@echo "Generating API contracts..."
	./scripts/generate-api-types.sh
