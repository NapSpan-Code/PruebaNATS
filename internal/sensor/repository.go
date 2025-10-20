// internal/sensor/repository.go
package sensor

import "context"

// Repository define la interfaz para persistencia de sensores
type Repository interface {
	Create(ctx context.Context, sensor *Sensor) error
	FindByID(ctx context.Context, id string) (*Sensor, error)
	FindAll(ctx context.Context) ([]*Sensor, error)
	Update(ctx context.Context, sensor *Sensor) error
	UpdateConfig(ctx context.Context, id string, config map[string]interface{}) error
	UpdateValues(ctx context.Context, id string, values map[string]interface{}) error
	Delete(ctx context.Context, id string) error
}
