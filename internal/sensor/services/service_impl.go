// internal/sensor/services/service_impl.go
package services

import (
	"context"

	"github.com/napspan/prueba/internal/config"
	"github.com/napspan/prueba/internal/sensor"
)

// SensorServicesImpl implementación de la interfaz SensorServices
type SensorServicesImpl struct {
	createSensorService *CreateSensorService
	saveReadingService  *SaveReadingService
	setConfigService    *SetConfigService
	repo                sensor.Repository
}

// NewSensorServices crea una nueva instancia de los servicios
func NewSensorServices(cfg *config.Config, repo sensor.Repository) SensorServices {
	return &SensorServicesImpl{
		createSensorService: NewCreateSensorService(cfg, repo),
		saveReadingService:  NewSaveReadingService(cfg, repo),
		setConfigService:    NewSetConfigService(cfg, repo),
		repo:                repo,
	}
}

// CreateSensor crea un nuevo sensor
func (s *SensorServicesImpl) CreateSensor(ctx context.Context, dto CreateSensorDto) (*sensor.Sensor, error) {
	return s.createSensorService.Execute(ctx, dto)
}

// SaveReading guarda una lectura de sensor
func (s *SensorServicesImpl) SaveReading(ctx context.Context, dto SaveReadingDto) error {
	return s.saveReadingService.Execute(ctx, dto)
}

// SetConfig establece la configuración de un sensor
func (s *SensorServicesImpl) SetConfig(ctx context.Context, dto SetConfigDto) error {
	return s.setConfigService.Execute(ctx, dto)
}

// GetSensor obtiene un sensor por ID
func (s *SensorServicesImpl) GetSensor(ctx context.Context, id string) (*sensor.Sensor, error) {
	return s.repo.FindByID(ctx, id)
}

// GetAllSensors obtiene todos los sensores
func (s *SensorServicesImpl) GetAllSensors(ctx context.Context) ([]*sensor.Sensor, error) {
	return s.repo.FindAll(ctx)
}
