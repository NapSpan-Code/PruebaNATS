// internal/sensor/services/SetConfig_test.go
package services

import (
	"context"
	"testing"

	"github.com/napspan/prueba/internal/config"
	"github.com/napspan/prueba/internal/sensor"
)

func TestSetConfigExecute(t *testing.T) {
	cfg := &config.Config{}
	repo := NewMockRepository()
	service := NewSetConfigService(cfg, repo)

	// Crear un sensor primero
	testSensor := &sensor.Sensor{
		ID:     "test-sensor-1",
		Type:   sensor.Temperature,
		Config: make(map[string]interface{}),
		Values: make(map[string]interface{}),
	}
	ctx := context.Background()
	repo.Create(ctx, testSensor)

	tests := []struct {
		name        string
		dto         SetConfigDto
		shouldError bool
	}{
		{
			name: "Valid Config",
			dto: SetConfigDto{
				SensorID: "test-sensor-1",
				Config: map[string]interface{}{
					"unit":           "celsius",
					"sampling_rate":  1000,
					"enable_logging": true,
				},
			},
			shouldError: false,
		},
		{
			name: "Empty Sensor ID",
			dto: SetConfigDto{
				SensorID: "",
				Config:   map[string]interface{}{"unit": "celsius"},
			},
			shouldError: true,
		},
		{
			name: "Empty Config",
			dto: SetConfigDto{
				SensorID: "test-sensor-1",
				Config:   map[string]interface{}{},
			},
			shouldError: true,
		},
		{
			name: "Nil Config",
			dto: SetConfigDto{
				SensorID: "test-sensor-1",
				Config:   nil,
			},
			shouldError: true,
		},
		{
			name: "Sensor Not Found",
			dto: SetConfigDto{
				SensorID: "non-existent",
				Config:   map[string]interface{}{"unit": "celsius"},
			},
			shouldError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.Execute(ctx, tt.dto)

			if tt.shouldError {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}
