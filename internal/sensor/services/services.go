// internal/sensor/services/services.go
package services

import (
	"context"

	"github.com/napspan/prueba/internal/sensor"
)

// SensorServices define la interfaz de servicios para sensores
type SensorServices interface {
	CreateSensor(ctx context.Context, dto CreateSensorDto) (*sensor.Sensor, error)
	SaveReading(ctx context.Context, dto SaveReadingDto) error
	SetConfig(ctx context.Context, dto SetConfigDto) error
	GetSensor(ctx context.Context, id string) (*sensor.Sensor, error)
	GetAllSensors(ctx context.Context) ([]*sensor.Sensor, error)
}
