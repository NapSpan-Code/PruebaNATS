// internal/sensor/services/SetConfig_bench_test.go
package services

import (
	"context"
	"testing"

	"github.com/napspan/prueba/internal/config"
	"github.com/napspan/prueba/internal/sensor"
)

func BenchmarkSetConfigExecute(b *testing.B) {
	cfg := &config.Config{}
	repo := NewMockRepository()
	service := NewSetConfigService(cfg, repo)

	// Crear sensor de prueba
	testSensor := &sensor.Sensor{
		ID:     "test-sensor-1",
		Type:   sensor.Temperature,
		Config: make(map[string]interface{}),
		Values: make(map[string]interface{}),
	}
	ctx := context.Background()
	repo.Create(ctx, testSensor)

	dto := SetConfigDto{
		SensorID: "test-sensor-1",
		Config: map[string]interface{}{
			"unit":           "celsius",
			"sampling_rate":  1000,
			"enable_logging": true,
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = service.Execute(ctx, dto)
	}
}
