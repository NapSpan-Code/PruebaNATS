-- migrations/001_create_sensors_table.sql
-- Tabla de sensores

CREATE TABLE IF NOT EXISTS sensors (
    id VARCHAR(255) PRIMARY KEY,
    type VARCHAR(50) NOT NULL,
    creation_ts TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_ts TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    config JSONB NOT NULL DEFAULT '{}'::jsonb,
    
    CONSTRAINT valid_sensor_type CHECK (
        type IN ('Temperature', 'Pressure', 'Humidity', 'AirQuality', 'Fire')
    )
);

-- Índices para mejorar performance
CREATE INDEX IF NOT EXISTS idx_sensors_type ON sensors(type);
CREATE INDEX IF NOT EXISTS idx_sensors_creation_ts ON sensors(creation_ts);
CREATE INDEX IF NOT EXISTS idx_sensors_update_ts ON sensors(update_ts);

-- Índice GIN para búsquedas en JSON
CREATE INDEX IF NOT EXISTS idx_sensors_config ON sensors USING GIN (config);

-- Trigger para actualizar update_ts automáticamente
CREATE OR REPLACE FUNCTION update_sensor_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.update_ts = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_sensor_timestamp
    BEFORE UPDATE ON sensors
    FOR EACH ROW
    EXECUTE FUNCTION update_sensor_timestamp();

COMMENT ON TABLE sensors IS 'Tabla de sensores IoT registrados en el sistema';
COMMENT ON COLUMN sensors.id IS 'Identificador único del sensor';
COMMENT ON COLUMN sensors.type IS 'Tipo de sensor (Temperature, Pressure, Humidity, AirQuality, Fire)';
COMMENT ON COLUMN sensors.creation_ts IS 'Timestamp de creación del sensor';
COMMENT ON COLUMN sensors.update_ts IS 'Timestamp de última actualización de configuración';
COMMENT ON COLUMN sensors.config IS 'Configuración actual del sensor en formato JSON';
