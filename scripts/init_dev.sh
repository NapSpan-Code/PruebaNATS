#!/bin/bash

# scripts/init_dev.sh
# Script para inicializar el entorno de desarrollo completo

set -e

GREEN='\033[0;32m'
CYAN='\033[0;36m'
YELLOW='\033[1;33m'
NC='\033[0m'

echo -e "${CYAN}╔═══════════════════════════════════════════════════════╗${NC}"
echo -e "${CYAN}║  Prueba IoT Backend - Development Setup              ║${NC}"
echo -e "${CYAN}╚═══════════════════════════════════════════════════════╝${NC}"
echo ""

# 1. Verificar Docker
echo -e "${CYAN}[1/6] Checking Docker...${NC}"
if ! command -v docker &> /dev/null; then
    echo -e "${YELLOW}⚠️  Docker not found${NC}"
    exit 1
fi
echo -e "${GREEN}✓ Docker OK${NC}"
echo ""

# 2. Setup del proyecto
echo -e "${CYAN}[2/6] Setting up project...${NC}"
make setup > /dev/null 2>&1
echo -e "${GREEN}✓ Project setup complete${NC}"
echo ""

# 3. Levantar servicios
echo -e "${CYAN}[3/6] Starting services (NATS + PostgreSQL)...${NC}"
make dev-up
sleep 3
echo ""

# 4. Ejecutar migraciones
echo -e "${CYAN}[4/6] Running database migrations...${NC}"
make migrate-docker
echo ""

# 5. Compilar todo
echo -e "${CYAN}[5/6] Building binaries...${NC}"
make build-local > /dev/null 2>&1
make build-simulators > /dev/null 2>&1
echo -e "${GREEN}✓ Binaries compiled${NC}"
echo ""

# 6. Status
echo -e "${CYAN}[6/6] Checking status...${NC}"
make dev-status
echo ""

echo -e "${GREEN}╔═══════════════════════════════════════════════════════╗${NC}"
echo -e "${GREEN}║  ✅ Development environment ready!                    ║${NC}"
echo -e "${GREEN}╚═══════════════════════════════════════════════════════╝${NC}"
echo ""
echo -e "${CYAN}Next steps:${NC}"
echo -e "  ${YELLOW}make run-local${NC}      # Start backend"
echo -e "  ${YELLOW}make simulate${NC}       # Start simulators"
echo -e "  ${YELLOW}make demo${NC}           # Start everything"
echo -e "  ${YELLOW}make db-stats${NC}       # View database stats"
echo ""
echo -e "${CYAN}DBeaver connection:${NC}"
echo -e "  Host: localhost"
echo -e "  Port: 5432"
echo -e "  Database: prueba"
echo -e "  User: postgres"
echo -e "  Password: postgres"
