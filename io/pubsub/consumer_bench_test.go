// io/pubsub/consumer_bench_test.go
package pubsub

import (
	"encoding/json"
	"testing"
)

func BenchmarkReadingMessageMarshal(b *testing.B) {
	msg := ReadingMessage{
		SensorID:   "test-1",
		SensorType: "Temperature",
		Reading: map[string]interface{}{
			"temperature": 25.5,
			"timestamp":   1234567890,
		},
		Timestamp: 1234567890,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = json.Marshal(msg)
	}
}

func BenchmarkReadingMessageUnmarshal(b *testing.B) {
	data := []byte(`{"sensor_id":"test-1","sensor_type":"Temperature","reading":{"temperature":25.5,"timestamp":1234567890},"timestamp":1234567890}`)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var msg ReadingMessage
		_ = json.Unmarshal(data, &msg)
	}
}

func BenchmarkConfigMessageMarshal(b *testing.B) {
	msg := ConfigMessage{
		SensorID: "test-1",
		Config: map[string]interface{}{
			"unit":          "celsius",
			"sampling_rate": 1000,
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = json.Marshal(msg)
	}
}
