// io/pubsub/consumer_test.go
package pubsub

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/napspan/prueba/internal/sensor"
	"github.com/napspan/prueba/internal/sensor/services"
)

// MockSensorServices es un mock de los servicios para tests
type MockSensorServices struct {
	createCalled     bool
	saveReadingDto   *services.SaveReadingDto
	setConfigDto     *services.SetConfigDto
	shouldReturnError bool
}

func (m *MockSensorServices) CreateSensor(ctx context.Context, dto services.CreateSensorDto) (*sensor.Sensor, error) {
	m.createCalled = true
	return &sensor.Sensor{ID: "test", Type: dto.Type}, nil
}

func (m *MockSensorServices) SaveReading(ctx context.Context, dto services.SaveReadingDto) error {
	m.saveReadingDto = &dto
	if m.shouldReturnError {
		return sensor.ErrSensorNotFound
	}
	return nil
}

func (m *MockSensorServices) SetConfig(ctx context.Context, dto services.SetConfigDto) error {
	m.setConfigDto = &dto
	if m.shouldReturnError {
		return sensor.ErrSensorNotFound
	}
	return nil
}

func (m *MockSensorServices) GetSensor(ctx context.Context, id string) (*sensor.Sensor, error) {
	return &sensor.Sensor{ID: id, Type: sensor.Temperature}, nil
}

func (m *MockSensorServices) GetAllSensors(ctx context.Context) ([]*sensor.Sensor, error) {
	return []*sensor.Sensor{}, nil
}

func TestReadingMessageSerialization(t *testing.T) {
	msg := ReadingMessage{
		SensorID:   "test-1",
		SensorType: "Temperature",
		Reading: map[string]interface{}{
			"temperature": 25.5,
			"timestamp":   1234567890,
		},
		Timestamp: 1234567890,
	}

	data, err := json.Marshal(msg)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	var deserialized ReadingMessage
	err = json.Unmarshal(data, &deserialized)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if deserialized.SensorID != msg.SensorID {
		t.Errorf("Expected SensorID %s, got %s", msg.SensorID, deserialized.SensorID)
	}
}

func TestConfigMessageSerialization(t *testing.T) {
	msg := ConfigMessage{
		SensorID: "test-1",
		Config: map[string]interface{}{
			"unit":          "celsius",
			"sampling_rate": 1000,
		},
	}

	data, err := json.Marshal(msg)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	var deserialized ConfigMessage
	err = json.Unmarshal(data, &deserialized)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if deserialized.SensorID != msg.SensorID {
		t.Errorf("Expected SensorID %s, got %s", msg.SensorID, deserialized.SensorID)
	}
}
