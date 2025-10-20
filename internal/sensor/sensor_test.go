// internal/sensor/sensor_test.go
package sensor

import (
	"testing"
)

func TestSensorTypeString(t *testing.T) {
	tests := []struct {
		name     string
		input    SensorType
		expected string
	}{
		{"Temperature", Temperature, "TEMPERATURE"},
		{"Pressure", Pressure, "PRESSURE"},
		{"Humidity", Humidity, "HUMIDITY"},
		{"AirQuality", AirQuality, "AIRQUALITY"},
		{"Fire", Fire, "FIRE"},
		{"Unknown", SensorType("invalid"), "UNKNOWN"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.input.String()
			if result != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestSensorTypeValidate(t *testing.T) {
	tests := []struct {
		name     string
		input    SensorType
		expected bool
	}{
		{"Valid Temperature", Temperature, true},
		{"Valid Pressure", Pressure, true},
		{"Valid Humidity", Humidity, true},
		{"Valid AirQuality", AirQuality, true},
		{"Valid Fire", Fire, true},
		{"Invalid Type", SensorType("invalid"), false},
		{"Empty Type", SensorType(""), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.input.Validate()
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestNewSensor(t *testing.T) {
	tests := []struct {
		name        string
		id          string
		sensorType  SensorType
		shouldError bool
	}{
		{"Valid Temperature Sensor", "sensor-1", Temperature, false},
		{"Valid Pressure Sensor", "sensor-2", Pressure, false},
		{"Invalid Sensor Type", "sensor-3", SensorType("invalid"), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sensor, err := NewSensor(tt.id, tt.sensorType)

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

			if sensor.ID != tt.id {
				t.Errorf("Expected ID %s, got %s", tt.id, sensor.ID)
			}

			if sensor.Type != tt.sensorType {
				t.Errorf("Expected Type %s, got %s", tt.sensorType, sensor.Type)
			}

			if sensor.Config == nil {
				t.Error("Config map should be initialized")
			}

			if sensor.Values == nil {
				t.Error("Values map should be initialized")
			}
		})
	}
}
