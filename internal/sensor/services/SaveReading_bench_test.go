// internal/sensor/services/SaveReading_bench_test.go
package services

import (
	"context"
	"testing"

	"github.com/napspan/prueba/internal/config"
	"github.com/napspan/prueba/internal/sensor"
)

func BenchmarkSaveReadingExecute(b *testing.B) {
	cfg := &config.Config{}
	repo := NewMockRepository()
	service := NewSaveReadingService(cfg, repo)

	// Crear sensor de prueba
	testSensor := &sensor.Sensor{
		ID:     "test-sensor-1",
		Type:   sensor.Temperature,
		Config: make(map[string]interface{}),
		Values: make(map[string]interface{}),
	}
	ctx := context.Background()
	repo.Create(ctx, testSensor)

	dto := SaveReadingDto{
		SensorID:   "test-sensor-1",
		SensorType: sensor.Temperature,
		Reading: map[string]interface{}{
			"temperature": 25.5,
			"timestamp":   1234567890,
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = service.Execute(ctx, dto)
	}
}
