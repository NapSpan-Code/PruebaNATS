// internal/sensor/services/CreateSensor.go
package services

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/napspan/prueba/internal/config"
	"github.com/napspan/prueba/internal/sensor"
)

// CreateSensorDto representa los datos necesarios para crear un sensor
type CreateSensorDto struct {
	ID     string                 `json:"id,omitempty"` // Ahora es opcional
	Type   sensor.SensorType      `json:"type"`
	Config map[string]interface{} `json:"config,omitempty"`
}

// CreateSensorService servicio para crear sensores
type CreateSensorService struct {
	config *config.Config
	repo   sensor.Repository
}

// NewCreateSensorService crea una nueva instancia del servicio
func NewCreateSensorService(cfg *config.Config, repo sensor.Repository) *CreateSensorService {
	return &CreateSensorService{
		config: cfg,
		repo:   repo,
	}
}

// Execute ejecuta la creación de un sensor
func (s *CreateSensorService) Execute(ctx context.Context, dto CreateSensorDto) (*sensor.Sensor, error) {
	if !dto.Type.Validate() {
		return nil, errors.New("tipo de sensor inválido")
	}

	// Generar ID único solo si no se proporciona
	id := dto.ID
	if id == "" {
		id = uuid.New().String()
	}

	// Crear el sensor
	newSensor, err := sensor.NewSensor(id, dto.Type)
	if err != nil {
		return nil, err
	}

	// Establecer configuración si se proporciona
	if dto.Config != nil {
		newSensor.Config = dto.Config
	}

	// Persistir en la BD
	if err := s.repo.Create(ctx, newSensor); err != nil {
		return nil, err
	}

	return newSensor, nil
}
