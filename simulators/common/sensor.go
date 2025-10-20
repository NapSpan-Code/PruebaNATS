// simulators/common/sensor.go
package common

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	"github.com/nats-io/nats.go"
)

// SensorSimulator interfaz común para todos los simuladores
type SensorSimulator interface {
	GetSensorType() string
	GetConfig() map[string]interface{}
	GenerateReading() map[string]interface{}
}

// BaseSensor estructura base para simuladores
type BaseSensor struct {
	ID       string
	Type     string
	NatsConn *nats.Conn
	Config   map[string]interface{}
	Interval time.Duration
}

// ReadingMessage estructura del mensaje de lectura
type ReadingMessage struct {
	SensorID   string                 `json:"sensor_id"`
	SensorType string                 `json:"sensor_type"`
	Reading    map[string]interface{} `json:"reading"`
	Timestamp  int64                  `json:"timestamp"`
}

// ConfigMessage estructura del mensaje de configuración
type ConfigMessage struct {
	SensorID string                 `json:"sensor_id"`
	Config   map[string]interface{} `json:"config"`
}

// NewBaseSensor crea un sensor base
func NewBaseSensor(id, sensorType string, natsURL string, config map[string]interface{}, interval time.Duration) (*BaseSensor, error) {
	nc, err := nats.Connect(natsURL)
	if err != nil {
		return nil, fmt.Errorf("error connecting to NATS: %w", err)
	}

	return &BaseSensor{
		ID:       id,
		Type:     sensorType,
		NatsConn: nc,
		Config:   config,
		Interval: interval,
	}, nil
}

// SendReading envía una lectura al backend
func (s *BaseSensor) SendReading(reading map[string]interface{}) error {
	msg := ReadingMessage{
		SensorID:   s.ID,
		SensorType: s.Type,
		Reading:    reading,
		Timestamp:  time.Now().Unix(),
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("error marshaling reading: %w", err)
	}

	if err := s.NatsConn.Publish("sensor.readings", data); err != nil {
		return fmt.Errorf("error publishing reading: %w", err)
	}

	return nil
}

// UpdateConfig envía una actualización de configuración
func (s *BaseSensor) UpdateConfig(config map[string]interface{}) error {
	msg := ConfigMessage{
		SensorID: s.ID,
		Config:   config,
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("error marshaling config: %w", err)
	}

	if err := s.NatsConn.Publish("sensor.config", data); err != nil {
		return fmt.Errorf("error publishing config: %w", err)
	}

	s.Config = config
	return nil
}

// Close cierra la conexión NATS
func (s *BaseSensor) Close() {
	if s.NatsConn != nil {
		s.NatsConn.Close()
	}
}

// RandomFloat genera un float aleatorio entre min y max
func RandomFloat(min, max float64) float64 {
	return min + rand.Float64()*(max-min)
}

// RandomInt genera un int aleatorio entre min y max
func RandomInt(min, max int) int {
	return min + rand.Intn(max-min+1)
}
