// io/pubsub/consumer.go
package pubsub

import (
	"context"
	"encoding/json"
	"log"

	"github.com/nats-io/nats.go"
	"github.com/napspan/prueba/internal/config"
	"github.com/napspan/prueba/internal/sensor"
	"github.com/napspan/prueba/internal/sensor/services"
)

// Consumer representa el consumidor de eventos NATS
type Consumer struct {
	conn            *nats.Conn
	config          *config.Config
	sensorServices  services.SensorServices
	subscriptions   []*nats.Subscription
}

// ReadingMessage mensaje de lectura de sensor
type ReadingMessage struct {
	SensorID   string                 `json:"sensor_id"`
	SensorType string                 `json:"sensor_type"`
	Reading    map[string]interface{} `json:"reading"`
	Timestamp  int64                  `json:"timestamp"`
}

// ConfigMessage mensaje de configuración de sensor
type ConfigMessage struct {
	SensorID string                 `json:"sensor_id"`
	Config   map[string]interface{} `json:"config"`
}

// NewConsumer crea una nueva instancia del consumidor
func NewConsumer(cfg *config.Config, sensorServices services.SensorServices) (*Consumer, error) {
	nc, err := nats.Connect(cfg.NatsURL)
	if err != nil {
		return nil, err
	}

	consumer := &Consumer{
		conn:           nc,
		config:         cfg,
		sensorServices: sensorServices,
		subscriptions:  make([]*nats.Subscription, 0),
	}

	// Iniciar suscripciones
	if err := consumer.subscribe(); err != nil {
		nc.Close()
		return nil, err
	}

	return consumer, nil
}

// subscribe se suscribe a los tópicos de NATS
func (c *Consumer) subscribe() error {
	// Suscripción para lecturas de sensores
	readingsSub, err := c.conn.Subscribe(c.config.NatsReadingsTopic, c.handleReading)
	if err != nil {
		return err
	}
	c.subscriptions = append(c.subscriptions, readingsSub)

	log.Printf("Suscrito a %s para recibir lecturas", c.config.NatsReadingsTopic)

	// Suscripción para configuraciones de sensores
	configSub, err := c.conn.Subscribe(c.config.NatsConfigTopic, c.handleConfig)
	if err != nil {
		return err
	}
	c.subscriptions = append(c.subscriptions, configSub)

	log.Printf("Suscrito a %s para recibir configuraciones", c.config.NatsConfigTopic)

	return nil
}

// handleReading maneja los mensajes de lectura
func (c *Consumer) handleReading(msg *nats.Msg) {
	var readingMsg ReadingMessage
	if err := json.Unmarshal(msg.Data, &readingMsg); err != nil {
		log.Printf("❌ Error al deserializar mensaje de lectura: %v", err)
		return
	}

	log.Printf("📥 Lectura recibida del sensor %s (tipo: %s)", readingMsg.SensorID, readingMsg.SensorType)

	ctx := context.Background()

	// Verificar si el sensor existe, si no, crearlo automáticamente
	_, err := c.sensorServices.GetSensor(ctx, readingMsg.SensorID)
	if err == sensor.ErrSensorNotFound {
		log.Printf("⚠️  Sensor %s no existe, creándolo automáticamente...", readingMsg.SensorID)
		
		// Crear el sensor con el ID específico
		createDto := services.CreateSensorDto{
			ID:     readingMsg.SensorID, // ← IMPORTANTE: pasar el ID
			Type:   sensor.SensorType(readingMsg.SensorType),
			Config: make(map[string]interface{}),
		}
		
		_, err := c.sensorServices.CreateSensor(ctx, createDto)
		if err != nil {
			log.Printf("❌ Error al crear sensor automáticamente: %v", err)
			c.sendErrorResponse(msg.Reply, err.Error())
			return
		}
		
		log.Printf("✅ Sensor %s creado automáticamente", readingMsg.SensorID)
	}

	// Crear DTO para guardar lectura
	dto := services.SaveReadingDto{
		SensorID:   readingMsg.SensorID,
		SensorType: sensor.SensorType(readingMsg.SensorType),
		Reading:    readingMsg.Reading,
	}

	// Guardar lectura usando el servicio
	if err := c.sensorServices.SaveReading(ctx, dto); err != nil {
		log.Printf("❌ Error al guardar lectura: %v", err)
		c.sendErrorResponse(msg.Reply, err.Error())
		return
	}

	log.Printf("✅ Lectura guardada para sensor %s", readingMsg.SensorID)
	c.sendSuccessResponse(msg.Reply)
}

// handleConfig maneja los mensajes de configuración
func (c *Consumer) handleConfig(msg *nats.Msg) {
	var configMsg ConfigMessage
	if err := json.Unmarshal(msg.Data, &configMsg); err != nil {
		log.Printf("❌ Error al deserializar mensaje de configuración: %v", err)
		return
	}

	log.Printf("📥 Configuración recibida para sensor %s", configMsg.SensorID)

	// Crear DTO para establecer configuración
	dto := services.SetConfigDto{
		SensorID: configMsg.SensorID,
		Config:   configMsg.Config,
	}

	// Establecer configuración usando el servicio
	ctx := context.Background()
	if err := c.sensorServices.SetConfig(ctx, dto); err != nil {
		log.Printf("❌ Error al establecer configuración: %v", err)
		c.sendErrorResponse(msg.Reply, err.Error())
		return
	}

	log.Printf("✅ Configuración establecida para sensor %s", configMsg.SensorID)
	c.sendSuccessResponse(msg.Reply)
}

// sendSuccessResponse envía una respuesta de éxito
func (c *Consumer) sendSuccessResponse(replyTo string) {
	if replyTo == "" {
		return
	}

	response := map[string]interface{}{
		"status":  "success",
		"message": "Operación completada exitosamente",
	}

	data, _ := json.Marshal(response)
	c.conn.Publish(replyTo, data)
}

// sendErrorResponse envía una respuesta de error
func (c *Consumer) sendErrorResponse(replyTo string, errMsg string) {
	if replyTo == "" {
		return
	}

	response := map[string]interface{}{
		"status":  "error",
		"message": errMsg,
	}

	data, _ := json.Marshal(response)
	c.conn.Publish(replyTo, data)
}

// Close cierra las suscripciones y la conexión
func (c *Consumer) Close() {
	for _, sub := range c.subscriptions {
		sub.Unsubscribe()
	}
	if c.conn != nil {
		c.conn.Close()
	}
}
