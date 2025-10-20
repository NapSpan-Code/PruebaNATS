// internal/infra/dao/sensor_test.go
package dao

import (
	"testing"

	"github.com/napspan/prueba/internal/sensor"
)

func TestNewSensor(t *testing.T) {
	domainSensor := &sensor.Sensor{
		ID:   "test-1",
		Type: sensor.Temperature,
		Config: map[string]interface{}{
			"unit": "celsius",
		},
		Values: map[string]interface{}{
			"temperature": 25.5,
		},
	}

	daoSensor := NewSensor(domainSensor)

	if daoSensor.ID != domainSensor.ID {
		t.Errorf("Expected ID %s, got %s", domainSensor.ID, daoSensor.ID)
	}

	if daoSensor.Type != string(domainSensor.Type) {
		t.Errorf("Expected Type %s, got %s", domainSensor.Type, daoSensor.Type)
	}

	if daoSensor.Config == nil {
		t.Error("Config should not be nil")
	}

	if daoSensor.Values == nil {
		t.Error("Values should not be nil")
	}

	if daoSensor.CreatedAt.IsZero() {
		t.Error("CreatedAt should be set")
	}

	if daoSensor.UpdatedAt.IsZero() {
		t.Error("UpdatedAt should be set")
	}
}

func TestToDomain(t *testing.T) {
	tests := []struct {
		name        string
		daoSensor   *Sensor
		shouldError bool
	}{
		{
			name: "Valid Temperature Sensor",
			daoSensor: &Sensor{
				ID:   "test-1",
				Type: "Temperature",
				Config: map[string]interface{}{
					"unit": "celsius",
				},
				Values: map[string]interface{}{
					"temperature": 25.5,
				},
			},
			shouldError: false,
		},
		{
			name: "Invalid Sensor Type",
			daoSensor: &Sensor{
				ID:     "test-2",
				Type:   "InvalidType",
				Config: map[string]interface{}{},
				Values: map[string]interface{}{},
			},
			shouldError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			domainSensor, err := tt.daoSensor.ToDomain()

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

			if domainSensor.ID != tt.daoSensor.ID {
				t.Errorf("Expected ID %s, got %s", tt.daoSensor.ID, domainSensor.ID)
			}

			if string(domainSensor.Type) != tt.daoSensor.Type {
				t.Errorf("Expected Type %s, got %s", tt.daoSensor.Type, domainSensor.Type)
			}
		})
	}
}
