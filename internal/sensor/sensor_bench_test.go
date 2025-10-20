// internal/sensor/sensor_bench_test.go
package sensor

import (
	"testing"
)

func BenchmarkSensorTypeString(b *testing.B) {
	st := Temperature
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = st.String()
	}
}

func BenchmarkSensorTypeValidate(b *testing.B) {
	st := Temperature
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = st.Validate()
	}
}

func BenchmarkNewSensor(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = NewSensor("sensor-1", Temperature)
	}
}

func BenchmarkSensorTypeValidateInvalid(b *testing.B) {
	st := SensorType("invalid")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = st.Validate()
	}
}
