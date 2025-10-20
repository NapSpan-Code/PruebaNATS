// internal/sensor/sensor.go
package sensor

import "fmt"

// SensorType representa el tipo de sensor
type SensorType string

// Constantes de tipos de sensores
const (
	Temperature SensorType = "Temperature"
	Pressure    SensorType = "Pressure"
	Humidity    SensorType = "Humidity"
	AirQuality  SensorType = "AirQuality"
	Fire        SensorType = "Fire"
)

// validSensorTypes mapa para validación de tipos
var validSensorTypes = map[SensorType]bool{
	Temperature: true,
	Pressure:    true,
	Humidity:    true,
	AirQuality:  true,
	Fire:        true,
}

// String devuelve la representación en string del tipo de sensor
func (st SensorType) String() string {
	switch st {
	case Temperature:
		return "TEMPERATURE"
	case Pressure:
		return "PRESSURE"
	case Humidity:
		return "HUMIDITY"
	case AirQuality:
		return "AIRQUALITY"
	case Fire:
		return "FIRE"
	default:
		return "UNKNOWN"
	}
}

// Validate valida si el tipo de sensor es válido
func (st SensorType) Validate() bool {
	return validSensorTypes[st]
}

// Sensor representa un dispositivo IoT sensor
type Sensor struct {
	ID     string
	Type   SensorType
	Config map[string]interface{}
	Values map[string]interface{}
}

// NewSensor crea una nueva instancia de Sensor
func NewSensor(id string, sensorType SensorType) (*Sensor, error) {
	if !sensorType.Validate() {
		return nil, fmt.Errorf("tipo de sensor inválido: %s", sensorType)
	}

	return &Sensor{
		ID:     id,
		Type:   sensorType,
		Config: make(map[string]interface{}),
		Values: make(map[string]interface{}),
	}, nil
}
