// internal/sensor/services/CreateSensor_bench_test.go
package services

import (
	"context"
	"testing"

	"github.com/napspan/prueba/internal/config"
	"github.com/napspan/prueba/internal/sensor"
)

func BenchmarkCreateSensorExecute(b *testing.B) {
	cfg := &config.Config{}
	repo := NewMockRepository()
	service := NewCreateSensorService(cfg, repo)
	ctx := context.Background()

	dto := CreateSensorDto{
		Type: sensor.Temperature,
		Config: map[string]interface{}{
			"unit": "celsius",
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = service.Execute(ctx, dto)
	}
}

func BenchmarkCreateSensorExecuteNoConfig(b *testing.B) {
	cfg := &config.Config{}
	repo := NewMockRepository()
	service := NewCreateSensorService(cfg, repo)
	ctx := context.Background()

	dto := CreateSensorDto{
		Type: sensor.Temperature,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = service.Execute(ctx, dto)
	}
}
