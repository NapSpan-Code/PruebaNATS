.PHONY: build run docker-build docker-run clean test bench deps lint help simulate

APP_NAME=prueba
DOCKER_IMAGE=prueba:latest
MAIN_PATH=./cmd/prueba
LOCAL_MAIN_PATH=./cmd/prueba-local

# Colores para output
CYAN=\033[0;36m
GREEN=\033[0;32m
YELLOW=\033[1;33m
NC=\033[0m # No Color

help: ## Muestra este mensaje de ayuda
	@echo "$(CYAN)Comandos disponibles:$(NC)"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Compila la aplicación
	@echo "$(CYAN)Building $(APP_NAME)...$(NC)"
	go build -o bin/$(APP_NAME) $(MAIN_PATH)

build-local: ## Compila la versión local
	@echo "$(CYAN)Building $(APP_NAME)-local...$(NC)"
	go build -o bin/$(APP_NAME)-local $(LOCAL_MAIN_PATH)

build-simulators: ## Compila los simuladores
	@echo "$(CYAN)Building simulators...$(NC)"
	go build -o bin/temp-simulator ./simulators/temperature
	go build -o bin/pressure-simulator ./simulators/pressure
	go build -o bin/humidity-simulator ./simulators/humidity
	@echo "$(GREEN)✓ Simulators compiled$(NC)"

run: ## Ejecuta la aplicación
	@echo "$(CYAN)Running $(APP_NAME)...$(NC)"
	go run $(MAIN_PATH)

run-local: build-local ## Ejecuta la versión local (desarrollo)
	@echo "$(CYAN)Running $(APP_NAME) in LOCAL mode...$(NC)"
	./bin/$(APP_NAME)-local

simulate: build-simulators ## Ejecuta todos los simuladores
	@echo "$(CYAN)Starting all sensor simulators...$(NC)"
	@echo "$(YELLOW)Press Ctrl+C to stop all simulators$(NC)"
	@trap 'kill 0' EXIT; \
	./bin/temp-simulator -id temp-001 & \
	./bin/pressure-simulator -id pressure-001 & \
	./bin/humidity-simulator -id humidity-001 & \
	wait

simulate-temp: build-simulators ## Ejecuta solo simulador de temperatura
	@echo "$(CYAN)Starting temperature simulator...$(NC)"
	./bin/temp-simulator -id temp-001

simulate-pressure: build-simulators ## Ejecuta solo simulador de presión
	@echo "$(CYAN)Starting pressure simulator...$(NC)"
	./bin/pressure-simulator -id pressure-001

simulate-humidity: build-simulators ## Ejecuta solo simulador de humedad
	@echo "$(CYAN)Starting humidity simulator...$(NC)"
	./bin/humidity-simulator -id humidity-001

demo: ## Demo completo (backend + simuladores)
	@echo "$(CYAN)Starting full demo...$(NC)"
	@echo "$(YELLOW)Starting backend in background...$(NC)"
	@./bin/$(APP_NAME)-local > backend.log 2>&1 & echo $$! > backend.pid
	@sleep 2
	@echo "$(GREEN)✓ Backend started (PID: $$(cat backend.pid))$(NC)"
	@echo "$(YELLOW)Starting simulators...$(NC)"
	@trap 'kill $$(cat backend.pid) 2>/dev/null; rm -f backend.pid backend.log; kill 0' EXIT; \
	$(MAKE) simulate

stop-demo: ## Detiene el demo
	@if [ -f backend.pid ]; then \
		kill $$(cat backend.pid) 2>/dev/null || true; \
		rm -f backend.pid backend.log; \
		echo "$(GREEN)✓ Demo stopped$(NC)"; \
	else \
		echo "$(YELLOW)No demo running$(NC)"; \
	fi

docker-build: ## Construye la imagen Docker
	@echo "$(CYAN)Building Docker image...$(NC)"
	docker build -f docker/Dockerfile -t $(DOCKER_IMAGE) .

docker-run: ## Ejecuta el contenedor Docker
	@echo "$(CYAN)Running Docker container...$(NC)"
	docker run --rm -it \
		--env-file .env \
		-p 8080:8080 \
		$(DOCKER_IMAGE)

test: ## Ejecuta todos los tests
	@echo "$(CYAN)Running tests...$(NC)"
	go test -v -race -coverprofile=coverage.out ./...
	@echo "$(CYAN)Coverage report:$(NC)"
	go tool cover -func=coverage.out

test-coverage: ## Genera reporte de cobertura HTML
	@echo "$(CYAN)Generating coverage report...$(NC)"
	go test -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "$(CYAN)Coverage report generated: coverage.html$(NC)"

bench: ## Ejecuta benchmarks
	@echo "$(CYAN)Running benchmarks...$(NC)"
	go test -bench=. -benchmem -run=^$$ ./...

bench-cpu: ## Ejecuta benchmarks con CPU profiling
	@echo "$(CYAN)Running benchmarks with CPU profiling...$(NC)"
	go test -bench=. -benchmem -cpuprofile=cpu.prof -run=^$$ ./...
	@echo "$(CYAN)To view profile: go tool pprof cpu.prof$(NC)"

bench-mem: ## Ejecuta benchmarks con memory profiling
	@echo "$(CYAN)Running benchmarks with memory profiling...$(NC)"
	go test -bench=. -benchmem -memprofile=mem.prof -run=^$$ ./...
	@echo "$(CYAN)To view profile: go tool pprof mem.prof$(NC)"

clean: ## Limpia archivos generados
	@echo "$(CYAN)Cleaning...$(NC)"
	rm -rf bin/
	rm -f coverage.out coverage.html
	rm -f cpu.prof mem.prof
	rm -f backend.pid backend.log
	go clean

deps: ## Descarga las dependencias
	@echo "$(CYAN)Downloading dependencies...$(NC)"
	go mod download
	go mod tidy

lint: ## Ejecuta el linter
	@echo "$(CYAN)Running linter...$(NC)"
	golangci-lint run --timeout=5m

fmt: ## Formatea el código
	@echo "$(CYAN)Formatting code...$(NC)"
	go fmt ./...

vet: ## Ejecuta go vet
	@echo "$(CYAN)Running go vet...$(NC)"
	go vet ./...

setup: deps ## Configura el entorno de desarrollo
	@echo "$(CYAN)Setting up development environment...$(NC)"
	@if [ ! -f .env ]; then \
		cp .env.example .env; \
		echo "$(CYAN)Created .env file from .env.example$(NC)"; \
	fi
	@echo "$(CYAN)Setup complete!$(NC)"

# Targets para desarrollo local
dev-nats: ## Inicia NATS en Docker para desarrollo
	@echo "$(CYAN)Starting NATS server...$(NC)"
	docker run -d --name nats-dev -p 4222:4222 -p 8222:8222 nats:latest
	@echo "$(GREEN)✓ NATS started at localhost:4222$(NC)"

dev-nats-stop: ## Detiene NATS de desarrollo
	@echo "$(CYAN)Stopping NATS server...$(NC)"
	docker stop nats-dev && docker rm nats-dev

dev-postgres: ## Inicia PostgreSQL en Docker para desarrollo
	@echo "$(CYAN)Starting PostgreSQL server...$(NC)"
	docker run -d --name postgres-dev \
		-e POSTGRES_USER=postgres \
		-e POSTGRES_PASSWORD=postgres \
		-e POSTGRES_DB=prueba \
		-p 5433:5432 \
		postgres:15-alpine
	@sleep 2
	@echo "$(GREEN)✓ PostgreSQL started at localhost:5432$(NC)"

dev-postgres-stop: ## Detiene PostgreSQL de desarrollo
	@echo "$(CYAN)Stopping PostgreSQL server...$(NC)"
	docker stop postgres-dev && docker rm postgres-dev

dev-up: dev-nats dev-postgres ## Inicia todos los servicios de desarrollo
	@echo "$(GREEN)✓ Development environment ready!$(NC)"
	@echo ""
	@echo "$(CYAN)Next steps:$(NC)"
	@echo "  1. make run-local      # Start backend"
	@echo "  2. make simulate       # Start all simulators"
	@echo "  or"
	@echo "  make demo              # Start everything at once"

dev-down: dev-nats-stop dev-postgres-stop ## Detiene todos los servicios de desarrollo
	@echo "$(CYAN)Development environment stopped$(NC)"

dev-status: ## Muestra el estado de los servicios
	@echo "$(CYAN)=== Development Services Status ===$(NC)"
	@echo ""
	@echo "$(CYAN)NATS:$(NC)"
	@docker ps --filter name=nats-dev --format "{{.Names}}: {{.Status}}" 2>/dev/null || echo "  Not running"
	@echo ""
	@echo "$(CYAN)PostgreSQL:$(NC)"
	@docker ps --filter name=postgres-dev --format "{{.Names}}: {{.Status}}" 2>/dev/null || echo "  Not running"
	@echo ""
	@echo "$(CYAN)Backend:$(NC)"
	@if [ -f backend.pid ]; then \
		if ps -p $$(cat backend.pid) > /dev/null 2>&1; then \
			echo "  Running (PID: $$(cat backend.pid))"; \
		else \
			echo "  Not running (stale PID file)"; \
		fi \
	else \
		echo "  Not running"; \
	fi

# Database migrations
migrate: ## Ejecuta las migraciones de base de datos
	@echo "$(CYAN)Running database migrations...$(NC)"
	@./scripts/run_migrations.sh
	@echo "$(GREEN)✓ Migrations completed$(NC)"

migrate-docker: ## Ejecuta migraciones en PostgreSQL de Docker
	@echo "$(CYAN)Running migrations on Docker PostgreSQL...$(NC)"
	@DB_HOST=localhost DB_PORT=5433 DB_NAME=prueba DB_USER=postgres DB_PASSWORD=postgres ./scripts/run_migrations.sh

db-shell: ## Abre shell de PostgreSQL
	@docker exec -it postgres-dev psql -U postgres -d prueba

db-reset: ## Resetea la base de datos (CUIDADO: borra todo)
	@echo "$(YELLOW)⚠️  This will DROP all tables and data!$(NC)"
	@read -p "Are you sure? (yes/NO): " confirm; \
	if [ "$$confirm" = "yes" ]; then \
		docker exec -it postgres-dev psql -U postgres -d prueba -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"; \
		echo "$(GREEN)✓ Database reset$(NC)"; \
		$(MAKE) migrate-docker; \
	else \
		echo "$(YELLOW)Cancelled$(NC)"; \
	fi

db-stats: ## Muestra estadísticas de la base de datos
	@echo "$(CYAN)=== Database Statistics ===$(NC)"
	@docker exec -it postgres-dev psql -U postgres -d prueba -c "\
		SELECT 'Sensors' as table, COUNT(*) as count FROM sensors \
		UNION ALL \
		SELECT 'Readings' as table, COUNT(*) as count FROM readings;"
	@echo ""
	@echo "$(CYAN)Latest sensors:$(NC)"
	@docker exec -it postgres-dev psql -U postgres -d prueba -c "\
		SELECT id, type, creation_ts FROM sensors ORDER BY creation_ts DESC LIMIT 5;"
	@echo ""
	@echo "$(CYAN)Latest readings:$(NC)"
	@docker exec -it postgres-dev psql -U postgres -d prueba -c "\
		SELECT sensor_id, values, ts FROM readings ORDER BY ts DESC LIMIT 5;"

clean-all: ## Limpieza completa (contenedores, binarios, cache)
	@./scripts/clean_all.sh

reset: clean-all setup ## Reset completo: limpia todo y reconfigura
	@echo "$(GREEN)Proyecto reseteado. Ejecuta 'make dev-up' para continuar$(NC)"

fresh-start: clean-all ## Inicio limpio: limpia, levanta servicios, migra y compila
	@echo "$(CYAN)Iniciando configuración limpia...$(NC)"
	@$(MAKE) setup
	@$(MAKE) dev-up
	@sleep 3
	@$(MAKE) migrate-docker
	@$(MAKE) build-local
	@$(MAKE) build-simulators
	@echo ""
	@echo "$(GREEN)╔═══════════════════════════════════════════════════════╗$(NC)"
	@echo "$(GREEN)║  ✅ Proyecto listo desde cero                        ║$(NC)"
	@echo "$(GREEN)╚═══════════════════════════════════════════════════════╝$(NC)"
	@echo ""
	@echo "$(CYAN)Siguiente paso:$(NC)"
	@echo "  make demo    # Ejecutar demo completo"
