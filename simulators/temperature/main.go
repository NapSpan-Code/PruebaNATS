// simulators/temperature/main.go
package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/napspan/prueba/simulators/common"
)

const (
	FormatCelsius    = "CELSIUS"
	FormatFahrenheit = "FAHRENHEIT"
	FormatKelvin     = "KELVIN"
)

type TemperatureSensor struct {
	*common.BaseSensor
	format        string
	minCelsius    float64
	maxCelsius    float64
	currentTemp   float64
	drift         float64
	changeConfig  bool
	configCounter int
}

func NewTemperatureSensor(id, natsURL string, interval time.Duration) (*TemperatureSensor, error) {
	config := map[string]interface{}{
		"format": FormatCelsius,
	}

	base, err := common.NewBaseSensor(id, "Temperature", natsURL, config, interval)
	if err != nil {
		return nil, err
	}

	sensor := &TemperatureSensor{
		BaseSensor:   base,
		format:       FormatCelsius,
		minCelsius:   15.0,
		maxCelsius:   35.0,
		currentTemp:  25.0, // Temperatura inicial
		drift:        0.5,  // Variación por lectura
		changeConfig: true,
	}

	return sensor, nil
}

func (t *TemperatureSensor) GenerateReading() map[string]interface{} {
	// Simular variación natural de temperatura
	change := common.RandomFloat(-t.drift, t.drift)
	t.currentTemp += change

	// Mantener dentro de rangos realistas
	if t.currentTemp < t.minCelsius {
		t.currentTemp = t.minCelsius + rand.Float64()
	}
	if t.currentTemp > t.maxCelsius {
		t.currentTemp = t.maxCelsius - rand.Float64()
	}

	// Convertir según formato configurado
	var temp float64
	switch t.format {
	case FormatCelsius:
		temp = t.currentTemp
	case FormatFahrenheit:
		temp = (t.currentTemp * 9 / 5) + 32
	case FormatKelvin:
		temp = t.currentTemp + 273.15
	}

	return map[string]interface{}{
		"temperature": fmt.Sprintf("%05.1f", temp),
		"format":      t.format,
	}
}

func (t *TemperatureSensor) Run() {
	log.Printf("🌡️  Temperature Sensor %s started", t.ID)
	log.Printf("📊 Format: %s, Range: %.1f°C - %.1f°C", t.format, t.minCelsius, t.maxCelsius)

	ticker := time.NewTicker(t.Interval)
	defer ticker.Stop()

	configTicker := time.NewTicker(30 * time.Second)
	defer configTicker.Stop()

	for {
		select {
		case <-ticker.C:
			reading := t.GenerateReading()
			if err := t.SendReading(reading); err != nil {
				log.Printf("❌ Error sending reading: %v", err)
			} else {
				log.Printf("📤 Sent: %v", reading)
			}

		case <-configTicker.C:
			if t.changeConfig {
				t.rotateFormat()
			}
		}
	}
}

func (t *TemperatureSensor) rotateFormat() {
	formats := []string{FormatCelsius, FormatFahrenheit, FormatKelvin}
	t.configCounter = (t.configCounter + 1) % len(formats)
	t.format = formats[t.configCounter]

	newConfig := map[string]interface{}{
		"format": t.format,
	}

	if err := t.UpdateConfig(newConfig); err != nil {
		log.Printf("❌ Error updating config: %v", err)
	} else {
		log.Printf("🔧 Config updated to format: %s", t.format)
	}
}

func main() {
	sensorID := flag.String("id", "temp-sensor-001", "Sensor ID")
	natsURL := flag.String("nats", "nats://localhost:4222", "NATS URL")
	interval := flag.Duration("interval", 3*time.Second, "Reading interval")
	configChange := flag.Bool("change-config", true, "Auto-change config every 30s")
	flag.Parse()

	rand.Seed(time.Now().UnixNano())

	sensor, err := NewTemperatureSensor(*sensorID, *natsURL, *interval)
	if err != nil {
		log.Fatalf("Failed to create sensor: %v", err)
	}
	defer sensor.Close()

	sensor.changeConfig = *configChange

	// Manejar señales de terminación
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("\n🛑 Shutting down temperature sensor...")
		sensor.Close()
		os.Exit(0)
	}()

	sensor.Run()
}
