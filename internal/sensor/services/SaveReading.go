// internal/sensor/services/SaveReading.go
package services

import (
	"context"
	"errors"

	"github.com/napspan/prueba/internal/config"
	"github.com/napspan/prueba/internal/sensor"
)

// SaveReadingDto representa los datos de una lectura de sensor
type SaveReadingDto struct {
	SensorID   string                 `json:"sensor_id"`
	SensorType sensor.SensorType      `json:"sensor_type"`
	Reading    map[string]interface{} `json:"reading"`
}

// SaveReadingService servicio para guardar lecturas de sensores
type SaveReadingService struct {
	config *config.Config
	repo   sensor.Repository
}

// NewSaveReadingService crea una nueva instancia del servicio
func NewSaveReadingService(cfg *config.Config, repo sensor.Repository) *SaveReadingService {
	return &SaveReadingService{
		config: cfg,
		repo:   repo,
	}
}

// Execute ejecuta el guardado de una lectura
func (s *SaveReadingService) Execute(ctx context.Context, dto SaveReadingDto) error {
	if dto.SensorID == "" {
		return errors.New("sensor_id es requerido")
	}

	if !dto.SensorType.Validate() {
		return errors.New("tipo de sensor inválido")
	}

	if dto.Reading == nil || len(dto.Reading) == 0 {
		return errors.New("lectura vacía")
	}

	// Verificar que el sensor existe
	existingSensor, err := s.repo.FindByID(ctx, dto.SensorID)
	if err != nil {
		return err
	}

	// Validar que el tipo coincide
	if existingSensor.Type != dto.SensorType {
		return errors.New("el tipo de sensor no coincide")
	}

	// Actualizar los valores del sensor
	if err := s.repo.UpdateValues(ctx, dto.SensorID, dto.Reading); err != nil {
		return err
	}

	return nil
}
