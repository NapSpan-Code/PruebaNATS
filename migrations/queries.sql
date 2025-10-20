-- migrations/queries.sql
-- Queries útiles para análisis de datos

-- ===== CONSULTAS BÁSICAS =====

-- Ver todos los sensores con su última configuración
SELECT 
    id,
    type,
    config,
    creation_ts,
    update_ts
FROM sensors
ORDER BY creation_ts DESC;

-- Ver todas las lecturas recientes
SELECT 
    r.id,
    r.sensor_id,
    s.type as sensor_type,
    r.values,
    r.ts
FROM readings r
JOIN sensors s ON r.sensor_id = s.id
ORDER BY r.ts DESC
LIMIT 50;

-- ===== ANÁLISIS POR SENSOR =====

-- Contar lecturas por sensor
SELECT 
    s.id,
    s.type,
    COUNT(r.id) as total_readings,
    MIN(r.ts) as first_reading,
    MAX(r.ts) as last_reading,
    NOW() - MAX(r.ts) as time_since_last
FROM sensors s
LEFT JOIN readings r ON s.id = r.sensor_id
GROUP BY s.id, s.type
ORDER BY total_readings DESC;

-- Ver sensores sin lecturas
SELECT 
    id,
    type,
    creation_ts,
    NOW() - creation_ts as age
FROM sensors s
WHERE NOT EXISTS (
    SELECT 1 FROM readings r WHERE r.sensor_id = s.id
)
ORDER BY creation_ts DESC;

-- ===== ANÁLISIS DE TEMPERATURA =====

-- Lecturas de sensores de temperatura
SELECT 
    sensor_id,
    values->>'temperature' as temperature,
    values->>'format' as format,
    ts
FROM readings r
JOIN sensors s ON r.sensor_id = s.id
WHERE s.type = 'Temperature'
ORDER BY ts DESC
LIMIT 20;

-- ===== ANÁLISIS DE PRESIÓN =====

-- Lecturas de sensores de presión
SELECT 
    sensor_id,
    values->>'pressure' as pressure,
    values->>'format' as format,
    ts
FROM readings r
JOIN sensors s ON r.sensor_id = s.id
WHERE s.type = 'Pressure'
ORDER BY ts DESC
LIMIT 20;

-- ===== ANÁLISIS DE HUMEDAD =====

-- Lecturas de sensores de humedad
SELECT 
    sensor_id,
    values->>'humidity' as humidity,
    values->>'unit' as unit,
    ts
FROM readings r
JOIN sensors s ON r.sensor_id = s.id
WHERE s.type = 'Humidity'
ORDER BY ts DESC
LIMIT 20;

-- ===== ANÁLISIS TEMPORAL =====

-- Lecturas por hora (últimas 24 horas)
SELECT 
    DATE_TRUNC('hour', ts) as hour,
    COUNT(*) as readings_count
FROM readings
WHERE ts > NOW() - INTERVAL '24 hours'
GROUP BY hour
ORDER BY hour DESC;

-- Lecturas por sensor por hora
SELECT 
    sensor_id,
    DATE_TRUNC('hour', ts) as hour,
    COUNT(*) as readings_count
FROM readings
WHERE ts > NOW() - INTERVAL '24 hours'
GROUP BY sensor_id, hour
ORDER BY sensor_id, hour DESC;

-- ===== BÚSQUEDAS EN JSON =====

-- Sensores con formato específico en config
SELECT 
    id,
    type,
    config->>'format' as format
FROM sensors
WHERE config->>'format' = 'CELSIUS';

-- Lecturas con valores específicos
SELECT 
    sensor_id,
    values,
    ts
FROM readings
WHERE values @> '{"format": "KELVIN"}';

-- ===== MANTENIMIENTO =====

-- Tamaño de las tablas
SELECT 
    tablename,
    pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) AS size
FROM pg_tables
WHERE schemaname = 'public'
ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC;

-- Limpiar lecturas antiguas (más de 7 días)
-- ⚠️ CUIDADO: Esto borra datos
-- DELETE FROM readings WHERE ts < NOW() - INTERVAL '7 days';
