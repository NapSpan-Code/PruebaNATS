-- migrations/002_create_readings_table.sql
-- Tabla de lecturas de sensores

CREATE TABLE IF NOT EXISTS readings (
    id BIGSERIAL PRIMARY KEY,
    sensor_id VARCHAR(255) NOT NULL,
    values JSONB NOT NULL,
    ts TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT fk_sensor
        FOREIGN KEY (sensor_id)
        REFERENCES sensors(id)
        ON DELETE CASCADE
);

-- Índices para mejorar performance
CREATE INDEX IF NOT EXISTS idx_readings_sensor_id ON readings(sensor_id);
CREATE INDEX IF NOT EXISTS idx_readings_ts ON readings(ts);
CREATE INDEX IF NOT EXISTS idx_readings_sensor_ts ON readings(sensor_id, ts DESC);

-- Índice GIN para búsquedas en JSON
CREATE INDEX IF NOT EXISTS idx_readings_values ON readings USING GIN (values);

COMMENT ON TABLE readings IS 'Tabla de lecturas de sensores IoT';
COMMENT ON COLUMN readings.id IS 'Identificador único autoincremental de la lectura';
COMMENT ON COLUMN readings.sensor_id IS 'ID del sensor que realizó la lectura';
COMMENT ON COLUMN readings.values IS 'Valores de la lectura en formato JSON';
COMMENT ON COLUMN readings.ts IS 'Timestamp de cuando se registró la lectura';
