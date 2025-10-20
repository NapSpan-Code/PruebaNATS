// internal/infra/dao/sensor_bench_test.go
package dao

import (
	"testing"

	"github.com/napspan/prueba/internal/sensor"
)

func BenchmarkNewSensor(b *testing.B) {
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

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = NewSensor(domainSensor)
	}
}

func BenchmarkToDomain(b *testing.B) {
	daoSensor := &Sensor{
		ID:   "test-1",
		Type: "Temperature",
		Config: map[string]interface{}{
			"unit": "celsius",
		},
		Values: map[string]interface{}{
			"temperature": 25.5,
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = daoSensor.ToDomain()
	}
}
