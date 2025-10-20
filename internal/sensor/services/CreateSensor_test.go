// internal/sensor/services/CreateSensor_test.go
package services

import (
	"context"
	"testing"

	"github.com/napspan/prueba/internal/config"
	"github.com/napspan/prueba/internal/sensor"
)

// MockRepository es un mock del repositorio para tests
type MockRepository struct {
	sensors map[string]*sensor.Sensor
}

func NewMockRepository() *MockRepository {
	return &MockRepository{
		sensors: make(map[string]*sensor.Sensor),
	}
}

func (m *MockRepository) Create(ctx context.Context, s *sensor.Sensor) error {
	m.sensors[s.ID] = s
	return nil
}

func (m *MockRepository) FindByID(ctx context.Context, id string) (*sensor.Sensor, error) {
	s, exists := m.sensors[id]
	if !exists {
		return nil, sensor.ErrSensorNotFound
	}
	return s, nil
}

func (m *MockRepository) FindAll(ctx context.Context) ([]*sensor.Sensor, error) {
	sensors := make([]*sensor.Sensor, 0, len(m.sensors))
	for _, s := range m.sensors {
		sensors = append(sensors, s)
	}
	return sensors, nil
}

func (m *MockRepository) Update(ctx context.Context, s *sensor.Sensor) error {
	if _, exists := m.sensors[s.ID]; !exists {
		return sensor.ErrSensorNotFound
	}
	m.sensors[s.ID] = s
	return nil
}

func (m *MockRepository) UpdateConfig(ctx context.Context, id string, config map[string]interface{}) error {
	s, exists := m.sensors[id]
	if !exists {
		return sensor.ErrSensorNotFound
	}
	s.Config = config
	return nil
}

func (m *MockRepository) UpdateValues(ctx context.Context, id string, values map[string]interface{}) error {
	s, exists := m.sensors[id]
	if !exists {
		return sensor.ErrSensorNotFound
	}
	s.Values = values
	return nil
}

func (m *MockRepository) Delete(ctx context.Context, id string) error {
	if _, exists := m.sensors[id]; !exists {
		return sensor.ErrSensorNotFound
	}
	delete(m.sensors, id)
	return nil
}

func TestCreateSensorExecute(t *testing.T) {
	cfg := &config.Config{}
	repo := NewMockRepository()
	service := NewCreateSensorService(cfg, repo)

	tests := []struct {
		name        string
		dto         CreateSensorDto
		shouldError bool
	}{
		{
			name: "Valid Temperature Sensor",
			dto: CreateSensorDto{
				Type: sensor.Temperature,
				Config: map[string]interface{}{
					"unit": "celsius",
				},
			},
			shouldError: false,
		},
		{
			name: "Valid Pressure Sensor Without Config",
			dto: CreateSensorDto{
				Type: sensor.Pressure,
			},
			shouldError: false,
		},
		{
			name: "Invalid Sensor Type",
			dto: CreateSensorDto{
				Type: sensor.SensorType("invalid"),
			},
			shouldError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			result, err := service.Execute(ctx, tt.dto)

			if tt.shouldError {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if result == nil {
				t.Error("Expected sensor but got nil")
				return
			}

			if result.Type != tt.dto.Type {
				t.Errorf("Expected type %s, got %s", tt.dto.Type, result.Type)
			}

			if tt.dto.Config != nil {
				if result.Config == nil {
					t.Error("Expected config to be set")
				}
			}
		})
	}
}
