// internal/infra/SensorRepository_bench_test.go
package infra

import (
	"context"
	"fmt"
	"testing"

	"github.com/napspan/prueba/internal/config"
	"github.com/napspan/prueba/internal/sensor"
)

func BenchmarkRepositoryCreate(b *testing.B) {
	cfg := &config.Config{}
	repo := NewSensorRepository(cfg, nil)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s := &sensor.Sensor{
			ID:     fmt.Sprintf("sensor-%d", i),
			Type:   sensor.Temperature,
			Config: map[string]interface{}{"unit": "celsius"},
			Values: map[string]interface{}{"temp": 25.5},
		}
		repo.Create(ctx, s)
	}
}

func BenchmarkRepositoryFindByID(b *testing.B) {
	cfg := &config.Config{}
	repo := NewSensorRepository(cfg, nil)
	ctx := context.Background()

	// Preparar datos
	testSensor := &sensor.Sensor{
		ID:     "test-1",
		Type:   sensor.Temperature,
		Config: map[string]interface{}{"unit": "celsius"},
		Values: map[string]interface{}{"temp": 25.5},
	}
	repo.Create(ctx, testSensor)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = repo.FindByID(ctx, "test-1")
	}
}

func BenchmarkRepositoryUpdateValues(b *testing.B) {
	cfg := &config.Config{}
	repo := NewSensorRepository(cfg, nil)
	ctx := context.Background()

	// Preparar datos
	testSensor := &sensor.Sensor{
		ID:     "test-1",
		Type:   sensor.Temperature,
		Config: map[string]interface{}{},
		Values: map[string]interface{}{},
	}
	repo.Create(ctx, testSensor)

	newValues := map[string]interface{}{
		"temp":      25.5,
		"timestamp": 1234567890,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = repo.UpdateValues(ctx, "test-1", newValues)
	}
}
