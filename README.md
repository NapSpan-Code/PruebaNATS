# Prueba - IoT Backend

Backend para gestión de múltiples dispositivos IoT que se comunican mediante NATS.

## 🏗️ Arquitectura

Este proyecto sigue los principios de **Domain-Driven Design (DDD)**.

## 🚀 Inicio Rápido
```bash
# 1. Configurar entorno
make setup

# 2. Iniciar servicios (NATS + PostgreSQL)
make dev-up

# 3. Ejecutar aplicación
make run
```

## 📋 Requisitos

- Go 1.21+
- Docker
- NATS Server
- PostgreSQL

## 🧪 Testing
```bash
# Ejecutar tests
make test

# Ejecutar benchmarks
make bench

# Cobertura
make test-coverage
```

## 📡 Tipos de Sensores

- `Temperature` - Sensores de temperatura
- `Pressure` - Sensores de presión
- `Humidity` - Sensores de humedad
- `AirQuality` - Sensores de calidad del aire
- `Fire` - Sensores de detección de fuego

## 🔧 Comandos Make
```bash
make help          # Ver todos los comandos
make build         # Compilar
make run           # Ejecutar
make test          # Tests
make bench         # Benchmarks
make docker-build  # Construir imagen Docker
make dev-up        # Iniciar servicios desarrollo
make dev-down      # Detener servicios desarrollo
```

## 📄 Licencia

MIT

## 🤖 Simuladores de Sensores

El proyecto incluye simuladores de sensores IoT para testing:

### Ejecutar todos los simuladores
```bash
# Opción 1: Backend + Simuladores juntos (DEMO)
make demo

# Opción 2: Manual
# Terminal 1
make run-local

# Terminal 2
make simulate
```

### Ejecutar simuladores individuales
```bash
make simulate-temp      # Solo temperatura
make simulate-pressure  # Solo presión
make simulate-humidity  # Solo humedad
```

### Características de los Simuladores

**🌡️ Temperature Sensor**
- Formatos: CELSIUS, FAHRENHEIT, KELVIN
- Rango: 15°C - 35°C
- Cambio automático de formato cada 30s
- Intervalo: 3 segundos

**🌪️ Pressure Sensor**
- Formatos: PASCALS, BARS, ATMOSPHERES
- Rango: 980 - 1050 hPa
- Cambio automático de formato cada 30s
- Intervalo: 4 segundos

**💧 Humidity Sensor**
- Unidad: liter/m³
- Rango: 5 - 25 g/m³
- Intervalo: 5 segundos

### Flags de CLI
```bash
# Personalizar sensores
./bin/temp-simulator \
  -id "my-temp-sensor" \
  -nats "nats://localhost:4222" \
  -interval 2s \
  -change-config=false
```

## 🚀 Quick Start Completo
```bash
# 1. Setup inicial
make setup

# 2. Levantar servicios (NATS + PostgreSQL)
make dev-up

# 3. Ejecutar demo completo
make demo
```

Verás logs de:
- ✅ Backend procesando mensajes
- 🌡️ Sensor temperatura enviando datos
- 🌪️ Sensor presión enviando datos
- 💧 Sensor humedad enviando datos

Para detener: `Ctrl+C`

## 📊 Comandos Útiles
```bash
make dev-status    # Ver estado de servicios
make stop-demo     # Detener demo
make dev-down      # Detener todos los servicios
make clean         # Limpiar archivos generados
```

## 🗄️ Base de Datos

### Estructura de Tablas

**`sensors`**
- `id` (VARCHAR) - ID único del sensor
- `type` (VARCHAR) - Tipo: Temperature, Pressure, Humidity, AirQuality, Fire
- `creation_ts` (TIMESTAMP) - Cuándo se creó el sensor
- `update_ts` (TIMESTAMP) - Última actualización de configuración
- `config` (JSONB) - Configuración actual del sensor

**`readings`**
- `id` (BIGSERIAL) - ID autoincremental
- `sensor_id` (VARCHAR FK) - Referencia al sensor
- `values` (JSONB) - Valores de la lectura
- `ts` (TIMESTAMP) - Cuándo se registró la lectura

### Migraciones
```bash
# Ejecutar migraciones
make migrate-docker

# Ver estado de la BD
make db-stats

# Abrir shell de PostgreSQL
make db-shell

# Resetear BD (⚠️ borra todo)
make db-reset
```

### Conectar con DBeaver
```
Host: localhost
Port: 5432
Database: prueba
User: postgres
Password: postgres
```

### Queries Útiles
```sql
-- Ver todos los sensores
SELECT * FROM sensors ORDER BY creation_ts DESC;

-- Ver lecturas recientes
SELECT 
    r.sensor_id,
    s.type,
    r.values,
    r.ts
FROM readings r
JOIN sensors s ON r.sensor_id = s.id
ORDER BY r.ts DESC
LIMIT 20;

-- Contar lecturas por sensor
SELECT 
    s.id,
    s.type,
    COUNT(r.id) as total_readings,
    MAX(r.ts) as last_reading
FROM sensors s
LEFT JOIN readings r ON s.id = r.sensor_id
GROUP BY s.id, s.type;

-- Ver última lectura de cada sensor (usa la vista)
SELECT * FROM latest_readings;

-- Ver estadísticas (usa la vista)
SELECT * FROM sensor_stats;
```
