#!/bin/bash

# scripts/verify_setup.sh
# Verifica que el setup de BD está correcto

set -e

GREEN='\033[0;32m'
RED='\033[0;31m'
CYAN='\033[0;36m'
NC='\033[0m'

echo -e "${CYAN}Verificando setup de base de datos...${NC}"
echo ""

DB_HOST="localhost"
DB_PORT="5433"
DB_NAME="prueba"
DB_USER="postgres"
DB_PASSWORD="postgres"

export PGPASSWORD=$DB_PASSWORD

# 1. Verificar conexión
echo -n "1. Conexión a PostgreSQL... "
if psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c '\q' 2>/dev/null; then
    echo -e "${GREEN}✓${NC}"
else
    echo -e "${RED}✗${NC}"
    exit 1
fi

# 2. Verificar tabla sensors
echo -n "2. Tabla 'sensors'... "
if psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c '\d sensors' > /dev/null 2>&1; then
    echo -e "${GREEN}✓${NC}"
else
    echo -e "${RED}✗${NC}"
    exit 1
fi

# 3. Verificar tabla readings
echo -n "3. Tabla 'readings'... "
if psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c '\d readings' > /dev/null 2>&1; then
    echo -e "${GREEN}✓${NC}"
else
    echo -e "${RED}✗${NC}"
    exit 1
fi

# 4. Verificar vistas
echo -n "4. Vista 'latest_readings'... "
if psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c '\d latest_readings' > /dev/null 2>&1; then
    echo -e "${GREEN}✓${NC}"
else
    echo -e "${RED}✗${NC}"
fi

echo -n "5. Vista 'sensor_stats'... "
if psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c '\d sensor_stats' > /dev/null 2>&1; then
    echo -e "${GREEN}✓${NC}"
else
    echo -e "${RED}✗${NC}"
fi

# 6. Verificar índices
echo -n "6. Índices... "
INDICES=$(psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -t -c "SELECT COUNT(*) FROM pg_indexes WHERE schemaname = 'public'")
if [ "$INDICES" -gt 5 ]; then
    echo -e "${GREEN}✓ ($INDICES índices)${NC}"
else
    echo -e "${RED}✗ (solo $INDICES índices)${NC}"
fi

echo ""
echo -e "${GREEN}✅ Verificación completada${NC}"
