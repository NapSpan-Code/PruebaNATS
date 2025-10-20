#!/bin/bash

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m'

echo -e "${CYAN}╔═══════════════════════════════════════════════════════╗${NC}"
echo -e "${CYAN}║  Limpieza completa del proyecto                      ║${NC}"
echo -e "${CYAN}╚═══════════════════════════════════════════════════════╝${NC}"
echo ""

# 1. Detener procesos
echo -e "${YELLOW}[1/6] Deteniendo procesos...${NC}"
pkill -f prueba-local 2>/dev/null || true
pkill -f simulator 2>/dev/null || true
make stop-demo 2>/dev/null || true
echo -e "${GREEN}✓ Procesos detenidos${NC}"

# 2. Detener y eliminar contenedores Docker
echo -e "${YELLOW}[2/6] Limpiando contenedores Docker...${NC}"
docker stop nats-dev 2>/dev/null || true
docker rm nats-dev 2>/dev/null || true
docker stop postgres-dev 2>/dev/null || true
docker rm postgres-dev 2>/dev/null || true
echo -e "${GREEN}✓ Contenedores eliminados${NC}"

# 3. Limpiar binarios y archivos generados
echo -e "${YELLOW}[3/6] Limpiando binarios...${NC}"
rm -rf bin/
rm -f backend.pid backend.log
rm -f coverage.out coverage.html
rm -f cpu.prof mem.prof
echo -e "${GREEN}✓ Binarios eliminados${NC}"

# 4. Limpiar caché de Go
echo -e "${YELLOW}[4/6] Limpiando caché de Go...${NC}"
go clean -cache -testcache -modcache 2>/dev/null || true
echo -e "${GREEN}✓ Caché limpiado${NC}"

# 5. Limpiar .env (opcional)
echo -e "${YELLOW}[5/6] Limpiando configuración...${NC}"
if [ -f .env ]; then
    echo -e "  ⚠️  .env existe. ¿Eliminarlo? (s/N)"
    read -n 1 -r
    echo
    if [[ $REPLY =~ ^[Ss]$ ]]; then
        rm .env
        echo -e "${GREEN}✓ .env eliminado${NC}"
    else
        echo -e "${CYAN}  .env conservado${NC}"
    fi
else
    echo -e "${CYAN}  No hay .env${NC}"
fi

# 6. Verificar limpieza
echo -e "${YELLOW}[6/6] Verificando...${NC}"
echo ""
echo -e "${CYAN}Contenedores:${NC}"
docker ps -a | grep -E 'nats-dev|postgres-dev' || echo "  Ninguno"
echo ""
echo -e "${CYAN}Procesos:${NC}"
pgrep -f 'prueba|simulator' || echo "  Ninguno"
echo ""

echo -e "${GREEN}╔═══════════════════════════════════════════════════════╗${NC}"
echo -e "${GREEN}║  ✅ Limpieza completa finalizada                     ║${NC}"
echo -e "${GREEN}╚═══════════════════════════════════════════════════════╝${NC}"
