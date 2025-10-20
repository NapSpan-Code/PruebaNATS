-- migrations/003_create_views.sql
-- Vistas útiles para análisis de datos

-- Vista con última lectura de cada sensor
CREATE OR REPLACE VIEW latest_readings AS
SELECT DISTINCT ON (r.sensor_id)
    s.id,
    s.type,
    s.config,
    r.values,
    r.ts as last_reading_ts,
    s.update_ts as last_config_update_ts
FROM sensors s
LEFT JOIN readings r ON s.id = r.sensor_id
ORDER BY r.sensor_id, r.ts DESC;

COMMENT ON VIEW latest_readings IS 'Vista con la última lectura de cada sensor';

-- Vista con estadísticas por sensor
CREATE OR REPLACE VIEW sensor_stats AS
SELECT 
    s.id,
    s.type,
    COUNT(r.id) as total_readings,
    MIN(r.ts) as first_reading,
    MAX(r.ts) as last_reading,
    s.creation_ts,
    s.update_ts
FROM sensors s
LEFT JOIN readings r ON s.id = r.sensor_id
GROUP BY s.id, s.type, s.creation_ts, s.update_ts;

COMMENT ON VIEW sensor_stats IS 'Estadísticas de lecturas por sensor';
