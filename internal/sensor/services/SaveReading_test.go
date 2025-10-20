// internal/sensor/services/SaveReading_test.go
package services

import (
	"context"
	"testing"

	"github.com/napspan/prueba/internal/config"
	"github.com/napspan/prueba/internal/sensor"
)

func TestSaveReadingExecute(t *testing.T) {
	cfg := &config.Config{}
	repo := NewMockRepository()
	service := NewSaveReadingService(cfg, repo)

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
		dto         SaveReadingDto
		shouldError bool
	}{
		{
			name: "Valid Reading",
			dto: SaveReadingDto{
				SensorID:   "test-sensor-1",
				SensorType: sensor.Temperature,
				Reading: map[string]interface{}{
					"temperature": 25.5,
					"timestamp":   1234567890,
				},
			},
			shouldError: false,
		},
		{
			name: "Empty Sensor ID",
			dto: SaveReadingDto{
				SensorID:   "",
				SensorType: sensor.Temperature,
				Reading:    map[string]interface{}{"temp": 25.5},
			},
			shouldError: true,
		},
		{
			name: "Invalid Sensor Type",
			dto: SaveReadingDto{
				SensorID:   "test-sensor-1",
				SensorType: sensor.SensorType("invalid"),
				Reading:    map[string]interface{}{"temp": 25.5},
			},
			shouldError: true,
		},
		{
			name: "Empty Reading",
			dto: SaveReadingDto{
				SensorID:   "test-sensor-1",
				SensorType: sensor.Temperature,
				Reading:    map[string]interface{}{},
			},
			shouldError: true,
		},
		{
			name: "Sensor Not Found",
			dto: SaveReadingDto{
				SensorID:   "non-existent",
				SensorType: sensor.Temperature,
				Reading:    map[string]interface{}{"temp": 25.5},
			},
			shouldError: true,
		},
		{
			name: "Type Mismatch",
			dto: SaveReadingDto{
				SensorID:   "test-sensor-1",
				SensorType: sensor.Pressure,
				Reading:    map[string]interface{}{"pressure": 1013},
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
