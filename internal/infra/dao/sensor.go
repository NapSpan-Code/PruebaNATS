// internal/infra/dao/sensor.go
package dao

import (
	"time"

	"github.com/napspan/prueba/internal/sensor"
)

// Sensor representa el modelo de sensor para la base de datos
type Sensor struct {
	ID        string                 `db:"id" bson:"_id,omitempty"`
	Type      string                 `db:"type" bson:"type"`
	Config    map[string]interface{} `db:"config" bson:"config"`
	Values    map[string]interface{} `db:"values" bson:"values"`
	CreatedAt time.Time              `db:"created_at" bson:"created_at"`
	UpdatedAt time.Time              `db:"updated_at" bson:"updated_at"`
}

// NewSensor crea un Sensor DAO desde un Sensor de dominio
func NewSensor(domainSensor *sensor.Sensor) *Sensor {
	now := time.Now()
	return &Sensor{
		ID:        domainSensor.ID,
		Type:      string(domainSensor.Type),
		Config:    domainSensor.Config,
		Values:    domainSensor.Values,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// ToDomain convierte el Sensor DAO a Sensor de dominio
func (s *Sensor) ToDomain() (*sensor.Sensor, error) {
	sensorType := sensor.SensorType(s.Type)
	
	if !sensorType.Validate() {
		return nil, sensor.ErrInvalidSensor
	}

	return &sensor.Sensor{
		ID:     s.ID,
		Type:   sensorType,
		Config: s.Config,
		Values: s.Values,
	}, nil
}

var (
	ErrSensorNotFound = sensor.ErrSensorNotFound
	ErrInvalidSensor  = sensor.ErrInvalidSensor
)
