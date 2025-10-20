// internal/sensor/services/SetConfig.go
package services

import (
	"context"
	"errors"

	"github.com/napspan/prueba/internal/config"
	"github.com/napspan/prueba/internal/sensor"
)

// SetConfigDto representa los datos de configuración de un sensor
type SetConfigDto struct {
	SensorID string                 `json:"sensor_id"`
	Config   map[string]interface{} `json:"config"`
}

// SetConfigService servicio para establecer configuración de sensores
type SetConfigService struct {
	config *config.Config
	repo   sensor.Repository
}

// NewSetConfigService crea una nueva instancia del servicio
func NewSetConfigService(cfg *config.Config, repo sensor.Repository) *SetConfigService {
	return &SetConfigService{
		config: cfg,
		repo:   repo,
	}
}

// Execute ejecuta la actualización de configuración
func (s *SetConfigService) Execute(ctx context.Context, dto SetConfigDto) error {
	if dto.SensorID == "" {
		return errors.New("sensor_id es requerido")
	}

	if dto.Config == nil || len(dto.Config) == 0 {
		return errors.New("configuración vacía")
	}

	// Verificar que el sensor existe
	_, err := s.repo.FindByID(ctx, dto.SensorID)
	if err != nil {
		return err
	}

	// Actualizar la configuración del sensor
	if err := s.repo.UpdateConfig(ctx, dto.SensorID, dto.Config); err != nil {
		return err
	}

	return nil
}
