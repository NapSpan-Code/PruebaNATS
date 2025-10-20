// internal/infra/SensorRepository_test.go
package infra

import (
	"context"
	"testing"

	"github.com/napspan/prueba/internal/config"
	"github.com/napspan/prueba/internal/sensor"
)

func TestSensorRepositoryCreate(t *testing.T) {
	cfg := &config.Config{}
	repo := NewSensorRepository(cfg, nil)

	testSensor := &sensor.Sensor{
		ID:     "test-1",
		Type:   sensor.Temperature,
		Config: map[string]interface{}{"unit": "celsius"},
		Values: map[string]interface{}{"temp": 25.5},
	}

	ctx := context.Background()
	err := repo.Create(ctx, testSensor)

	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
}

func TestSensorRepositoryFindByID(t *testing.T) {
	cfg := &config.Config{}
	repo := NewSensorRepository(cfg, nil)
	ctx := context.Background()

	testSensor := &sensor.Sensor{
		ID:     "test-1",
		Type:   sensor.Temperature,
		Config: map[string]interface{}{"unit": "celsius"},
		Values: map[string]interface{}{"temp": 25.5},
	}

	// Crear sensor primero
	repo.Create(ctx, testSensor)

	// Buscar sensor
	found, err := repo.FindByID(ctx, "test-1")
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if found.ID != testSensor.ID {
		t.Errorf("Expected ID %s, got %s", testSensor.ID, found.ID)
	}

	// Buscar sensor inexistente
	_, err = repo.FindByID(ctx, "non-existent")
	if err != sensor.ErrSensorNotFound {
		t.Error("Expected ErrSensorNotFound")
	}
}

func TestSensorRepositoryFindAll(t *testing.T) {
	cfg := &config.Config{}
	repo := NewSensorRepository(cfg, nil)
	ctx := context.Background()

	sensors := []*sensor.Sensor{
		{ID: "test-1", Type: sensor.Temperature, Config: make(map[string]interface{}), Values: make(map[string]interface{})},
		{ID: "test-2", Type: sensor.Pressure, Config: make(map[string]interface{}), Values: make(map[string]interface{})},
		{ID: "test-3", Type: sensor.Humidity, Config: make(map[string]interface{}), Values: make(map[string]interface{})},
	}

	for _, s := range sensors {
		repo.Create(ctx, s)
	}

	found, err := repo.FindAll(ctx)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if len(found) != len(sensors) {
		t.Errorf("Expected %d sensors, got %d", len(sensors), len(found))
	}
}

func TestSensorRepositoryUpdateConfig(t *testing.T) {
	cfg := &config.Config{}
	repo := NewSensorRepository(cfg, nil)
	ctx := context.Background()

	testSensor := &sensor.Sensor{
		ID:     "test-1",
		Type:   sensor.Temperature,
		Config: map[string]interface{}{"unit": "celsius"},
		Values: map[string]interface{}{},
	}

	repo.Create(ctx, testSensor)

	newConfig := map[string]interface{}{
		"unit":          "fahrenheit",
		"sampling_rate": 1000,
	}

	err := repo.UpdateConfig(ctx, "test-1", newConfig)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	// Verificar actualización
	updated, _ := repo.FindByID(ctx, "test-1")
	if updated.Config["unit"] != "fahrenheit" {
		t.Error("Config was not updated")
	}
}

func TestSensorRepositoryUpdateValues(t *testing.T) {
	cfg := &config.Config{}
	repo := NewSensorRepository(cfg, nil)
	ctx := context.Background()

	testSensor := &sensor.Sensor{
		ID:     "test-1",
		Type:   sensor.Temperature,
		Config: map[string]interface{}{},
		Values: map[string]interface{}{"temp": 20.0},
	}

	repo.Create(ctx, testSensor)

	newValues := map[string]interface{}{
		"temp":      25.5,
		"timestamp": 1234567890,
	}

	err := repo.UpdateValues(ctx, "test-1", newValues)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	// Verificar actualización
	updated, _ := repo.FindByID(ctx, "test-1")
	if updated.Values["temp"] != 25.5 {
		t.Error("Values were not updated")
	}
}

func TestSensorRepositoryDelete(t *testing.T) {
	cfg := &config.Config{}
	repo := NewSensorRepository(cfg, nil)
	ctx := context.Background()

	testSensor := &sensor.Sensor{
		ID:     "test-1",
		Type:   sensor.Temperature,
		Config: map[string]interface{}{},
		Values: map[string]interface{}{},
	}

	repo.Create(ctx, testSensor)

	err := repo.Delete(ctx, "test-1")
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	// Verificar que fue eliminado
	_, err = repo.FindByID(ctx, "test-1")
	if err != sensor.ErrSensorNotFound {
		t.Error("Expected sensor to be deleted")
	}
}
