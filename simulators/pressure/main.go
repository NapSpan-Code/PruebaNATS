// simulators/pressure/main.go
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
	FormatAtmospheres = "ATMOSPHERES"
	FormatBars        = "BARS"
	FormatPascals     = "PASCALS"
)

type PressureSensor struct {
	*common.BaseSensor
	format          string
	minPascals      float64
	maxPascals      float64
	currentPressure float64
	drift           float64
	changeConfig    bool
	configCounter   int
}

func NewPressureSensor(id, natsURL string, interval time.Duration) (*PressureSensor, error) {
	config := map[string]interface{}{
		"format": FormatPascals,
	}

	base, err := common.NewBaseSensor(id, "Pressure", natsURL, config, interval)
	if err != nil {
		return nil, err
	}

	sensor := &PressureSensor{
		BaseSensor:      base,
		format:          FormatPascals,
		minPascals:      98000.0,  // 980 hPa
		maxPascals:      105000.0, // 1050 hPa
		currentPressure: 101325.0, // 1 atm
		drift:           200.0,
		changeConfig:    true,
	}

	return sensor, nil
}

func (p *PressureSensor) GenerateReading() map[string]interface{} {
	// Simular variación natural de presión
	change := common.RandomFloat(-p.drift, p.drift)
	p.currentPressure += change

	// Mantener dentro de rangos realistas
	if p.currentPressure < p.minPascals {
		p.currentPressure = p.minPascals + rand.Float64()*100
	}
	if p.currentPressure > p.maxPascals {
		p.currentPressure = p.maxPascals - rand.Float64()*100
	}

	// Convertir según formato configurado
	var pressure float64
	switch p.format {
	case FormatPascals:
		pressure = p.currentPressure
	case FormatBars:
		pressure = p.currentPressure / 100000.0
	case FormatAtmospheres:
		pressure = p.currentPressure / 101325.0
	}

	return map[string]interface{}{
		"pressure": fmt.Sprintf("%.2f", pressure),
		"format":   p.format,
	}
}

func (p *PressureSensor) Run() {
	log.Printf("🌪️  Pressure Sensor %s started", p.ID)
	log.Printf("📊 Format: %s, Range: %.0f Pa - %.0f Pa", p.format, p.minPascals, p.maxPascals)

	ticker := time.NewTicker(p.Interval)
	defer ticker.Stop()

	configTicker := time.NewTicker(30 * time.Second)
	defer configTicker.Stop()

	for {
		select {
		case <-ticker.C:
			reading := p.GenerateReading()
			if err := p.SendReading(reading); err != nil {
				log.Printf("❌ Error sending reading: %v", err)
			} else {
				log.Printf("📤 Sent: %v", reading)
			}

		case <-configTicker.C:
			if p.changeConfig {
				p.rotateFormat()
			}
		}
	}
}

func (p *PressureSensor) rotateFormat() {
	formats := []string{FormatPascals, FormatBars, FormatAtmospheres}
	p.configCounter = (p.configCounter + 1) % len(formats)
	p.format = formats[p.configCounter]

	newConfig := map[string]interface{}{
		"format": p.format,
	}

	if err := p.UpdateConfig(newConfig); err != nil {
		log.Printf("❌ Error updating config: %v", err)
	} else {
		log.Printf("🔧 Config updated to format: %s", p.format)
	}
}

func main() {
	sensorID := flag.String("id", "pressure-sensor-001", "Sensor ID")
	natsURL := flag.String("nats", "nats://localhost:4222", "NATS URL")
	interval := flag.Duration("interval", 4*time.Second, "Reading interval")
	configChange := flag.Bool("change-config", true, "Auto-change config every 30s")
	flag.Parse()

	rand.Seed(time.Now().UnixNano())

	sensor, err := NewPressureSensor(*sensorID, *natsURL, *interval)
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
		log.Println("\n🛑 Shutting down pressure sensor...")
		sensor.Close()
		os.Exit(0)
	}()

	sensor.Run()
}
