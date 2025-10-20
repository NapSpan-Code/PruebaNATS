// internal/sensor/services/integration_test.go
//go:build integration
// +build integration

package services

import (
	"context"
	"testing"

	"github.com/napspan/prueba/internal/config"
	"github.com/napspan/prueba/internal/infra"
	"github.com/napspan/prueba/internal/sensor"
)

// TestIntegrationSensorWorkflow prueba el flujo completo de un sensor
// Ejecutar con: go test -tags=integration
func TestIntegrationSensorWorkflow(t *testing.T) {
	// Configurar
	cfg := &config.Config{}

	// Crear repositorio
	repo := infra.NewSensorRepository(cfg, nil)

	// Crear servicios
	services := NewSensorServices(cfg, repo)

	ctx := context.Background()

	// 1. Crear sensor
	t.Run("Create Sensor", func(t *testing.T) {
		dto := CreateSensorDto{
			Type: sensor.Temperature,
			Config: map[string]interface{}{
				"unit": "celsius",
				"sampling_rate": 1000,
			},
		}

		created, err := services.CreateSensor(ctx, dto)
		if err != nil {
			t.Fatalf("Error creating sensor: %v", err)
		}

		if created.Type != sensor.Temperature {
			t.Errorf("Expected type %s, got %s", sensor.Temperature, created.Type)
		}

		// 2. Guardar lectura
		t.Run("Save Reading", func(t *testing.T) {
			readingDto := SaveReadingDto{
				SensorID: created.ID,
				SensorType: sensor.Temperature,
				Reading: map[string]interface{}{
					"temperature": 25.5,
					"timestamp": 1234567890,
				},
			}

			err := services.SaveReading(ctx, readingDto)
			if err != nil {
				t.Fatalf("Error saving reading: %v", err)
			}

			// Verificar que se guardó
			retrieved, err := services.GetSensor(ctx, created.ID)
			if err != nil {
				t.Fatalf("Error retrieving sensor: %v", err)
			}

			if temp, ok := retrieved.Values["temperature"].(float64); !ok || temp != 25.5 {
				t.Errorf("Expected temperature 25.5, got %v", retrieved.Values["temperature"])
			}
		})

		// 3. Actualizar configuración
		t.Run("Update Config", func(t *testing.T) {
			configDto := SetConfigDto{
				SensorID: created.ID,
				Config: map[string]interface{}{
					"unit": "fahrenheit",
					"sampling_rate": 2000,
				},
			}

			err := services.SetConfig(ctx, configDto)
			if err != nil {
				t.Fatalf("Error updating config: %v", err)
			}

			// Verificar que se actualizó
			retrieved, err := services.GetSensor(ctx, created.ID)
			if err != nil {
				t.Fatalf("Error retrieving sensor: %v", err)
			}

			if unit, ok := retrieved.Config["unit"].(string); !ok || unit != "fahrenheit" {
				t.Errorf("Expected unit fahrenheit, got %v", retrieved.Config["unit"])
			}
		})
	})
}
