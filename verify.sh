#!/bin/bash

echo "🔍 Verificando estructura del proyecto..."

errors=0

# Verificar directorios
dirs=(
    "cmd/prueba"
    "internal/sensor/services"
    "internal/infra/dao"
    "internal/config"
    "io/pubsub"
    "docs"
    "docker"
)

for dir in "${dirs[@]}"; do
    if [ ! -d "$dir" ]; then
        echo "❌ Falta directorio: $dir"
        ((errors++))
    else
        echo "✅ $dir"
    fi
done

# Verificar archivos clave
files=(
    "go.mod"
    "Makefile"
    ".gitignore"
    ".env.example"
    "cmd/prueba/main.go"
    "internal/sensor/sensor.go"
    "internal/config/Config.go"
)

for file in "${files[@]}"; do
    if [ ! -f "$file" ]; then
        echo "❌ Falta archivo: $file"
        ((errors++))
    else
        echo "✅ $file"
    fi
done

echo ""
if [ $errors -eq 0 ]; then
    echo "✨ ¡Todo correcto! Proyecto listo."
    echo ""
    echo "Próximos pasos:"
    echo "  1. make setup"
    echo "  2. make dev-up"
    echo "  3. make run"
else
    echo "⚠️  Se encontraron $errors errores"
    exit 1
fi
