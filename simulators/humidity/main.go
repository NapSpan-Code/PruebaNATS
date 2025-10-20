// simulators/humidity/main.go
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

type HumiditySensor struct {
	*common.BaseSensor
	minHumidity     float64
	maxHumidity     float64
	currentHumidity float64
	drift           float64
}

func NewHumiditySensor(id, natsURL string, interval time.Duration) (*HumiditySensor, error) {
	config := map[string]interface{}{
		"unit": "liter/m3",
	}

	base, err := common.NewBaseSensor(id, "Humidity", natsURL, config, interval)
	if err != nil {
		return nil, err
	}

	sensor := &HumiditySensor{
		BaseSensor:      base,
		minHumidity:     5.0,  // g/m³ (muy seco)
		maxHumidity:     25.0, // g/m³ (muy húmedo)
		currentHumidity: 12.0, // g/m³ (normal)
		drift:           0.8,
	}

	return sensor, nil
}

func (h *HumiditySensor) GenerateReading() map[string]interface{} {
	// Simular variación natural de humedad
	change := common.RandomFloat(-h.drift, h.drift)
	h.currentHumidity += change

	// Mantener dentro de rangos realistas
	if h.currentHumidity < h.minHumidity {
		h.currentHumidity = h.minHumidity + rand.Float64()
	}
	if h.currentHumidity > h.maxHumidity {
		h.currentHumidity = h.maxHumidity - rand.Float64()
	}

	// Convertir g/m³ a liter/m³ (aproximación: 1 g/m³ ≈ 0.001 liter/m³)
	humidityLiterM3 := h.currentHumidity * 0.001

	return map[string]interface{}{
		"humidity": fmt.Sprintf("%.4f", humidityLiterM3),
		"unit":     "liter/m3",
	}
}

func (h *HumiditySensor) Run() {
	log.Printf("💧 Humidity Sensor %s started", h.ID)
	log.Printf("📊 Range: %.1f - %.1f g/m³", h.minHumidity, h.maxHumidity)

	ticker := time.NewTicker(h.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			reading := h.GenerateReading()
			if err := h.SendReading(reading); err != nil {
				log.Printf("❌ Error sending reading: %v", err)
			} else {
				log.Printf("📤 Sent: %v", reading)
			}
		}
	}
}

func main() {
	sensorID := flag.String("id", "humidity-sensor-001", "Sensor ID")
	natsURL := flag.String("nats", "nats://localhost:4222", "NATS URL")
	interval := flag.Duration("interval", 5*time.Second, "Reading interval")
	flag.Parse()

	rand.Seed(time.Now().UnixNano())

	sensor, err := NewHumiditySensor(*sensorID, *natsURL, *interval)
	if err != nil {
		log.Fatalf("Failed to create sensor: %v", err)
	}
	defer sensor.Close()

	// Manejar señales de terminación
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("\n🛑 Shutting down humidity sensor...")
		sensor.Close()
		os.Exit(0)
	}()

	sensor.Run()
}
