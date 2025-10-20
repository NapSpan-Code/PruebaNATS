// internal/sensor/errors.go
package sensor

import "errors"

var (
	ErrSensorNotFound = errors.New("sensor not found")
	ErrInvalidSensor  = errors.New("invalid sensor")
)
