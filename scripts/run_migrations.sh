#!/bin/bash

# scripts/run_migrations.sh
# Script para ejecutar migraciones de base de datos

set -e

# Colores
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m'

# Configuración por defecto
DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_NAME="${DB_NAME:-prueba}"
DB_USER="${DB_USER:-postgres}"
DB_PASSWORD="${DB_PASSWORD:-postgres}"

MIGRATIONS_DIR="./migrations"

echo -e "${YELLOW}🔧 Running database migrations...${NC}"
echo -e "Database: ${DB_USER}@${DB_HOST}:${DB_PORT}/${DB_NAME}"
echo ""

# Verificar que psql está instalado
if ! command -v psql &> /dev/null; then
    echo -e "${RED}❌ psql not found. Please install PostgreSQL client.${NC}"
    exit 1
fi

# Probar conexión
echo -e "${YELLOW}Testing connection...${NC}"
export PGPASSWORD=$DB_PASSWORD
if ! psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c '\q' 2>/dev/null; then
    echo -e "${RED}❌ Cannot connect to database${NC}"
    exit 1
fi
echo -e "${GREEN}✓ Connection successful${NC}"
echo ""

# Ejecutar cada migración
for migration in $(ls -1 $MIGRATIONS_DIR/*.sql | sort); do
    filename=$(basename $migration)
    echo -e "${YELLOW}Running: $filename${NC}"
    
    if psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f $migration > /dev/null 2>&1; then
        echo -e "${GREEN}✓ $filename applied successfully${NC}"
    else
        echo -e "${RED}❌ Error applying $filename${NC}"
        exit 1
    fi
done

echo ""
echo -e "${GREEN}✅ All migrations completed successfully!${NC}"
