// io/pubsub/publisher.go
package pubsub

import (
	"encoding/json"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/napspan/prueba/internal/config"
)

// Publisher representa el publicador de eventos NATS
type Publisher struct {
	conn   *nats.Conn
	config *config.Config
}

// NewPublisher crea una nueva instancia del publicador
func NewPublisher(cfg *config.Config) (*Publisher, error) {
	nc, err := nats.Connect(cfg.NatsURL)
	if err != nil {
		return nil, err
	}

	return &Publisher{
		conn:   nc,
		config: cfg,
	}, nil
}

// PublishConfig publica una configuración para un sensor
func (p *Publisher) PublishConfig(sensorID string, config map[string]interface{}) error {
	msg := ConfigMessage{
		SensorID: sensorID,
		Config:   config,
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	return p.conn.Publish(p.config.NatsConfigTopic, data)
}

// PublishConfigWithResponse publica una configuración y espera respuesta
func (p *Publisher) PublishConfigWithResponse(sensorID string, config map[string]interface{}, timeout time.Duration) ([]byte, error) {
	msg := ConfigMessage{
		SensorID: sensorID,
		Config:   config,
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return nil, err
	}

	response, err := p.conn.Request(p.config.NatsConfigTopic, data, timeout)
	if err != nil {
		return nil, err
	}

	return response.Data, nil
}

// Close cierra la conexión
func (p *Publisher) Close() {
	if p.conn != nil {
		p.conn.Close()
	}
}
