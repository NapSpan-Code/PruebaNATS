// cmd/prueba/main.go
package main

import (
	"database/sql"
	"log"
	"os"
	"os/signal"
	"syscall"

	_ "github.com/lib/pq"
	"github.com/napspan/prueba/internal/config"
	"github.com/napspan/prueba/internal/infra"
	"github.com/napspan/prueba/internal/sensor/services"
	"github.com/napspan/prueba/io/pubsub"
)

func main() {
	log.Println("=== Iniciando Prueba IoT Backend ===")

	// Cargar configuración
	cfg := config.Load()
	log.Printf("Configuración cargada - Environment: %s, Port: %s", cfg.Environment, cfg.Port)

	// Abrir conexión a la base de datos
	db, err := openDatabaseConnection(cfg)
	if err != nil {
		log.Fatalf("Error al conectar a la base de datos: %v", err)
	}
	defer db.Close()
	log.Println("✓ Conexión a base de datos establecida")

	// Crear repositorio de sensores
	sensorRepo := infra.NewSensorRepository(cfg, db)
	log.Println("✓ Repositorio de sensores inicializado")

	// Crear servicios de sensores
	sensorServices := services.NewSensorServices(cfg, sensorRepo)
	log.Println("✓ Servicios de sensores inicializados")

	// Crear consumer de NATS
	consumer, err := pubsub.NewConsumer(cfg, sensorServices)
	if err != nil {
		log.Fatalf("Error al crear consumer NATS: %v", err)
	}
	defer consumer.Close()
	log.Printf("✓ Consumer NATS conectado a %s", cfg.NatsURL)

	// Crear publisher de NATS (opcional, para publicar configuraciones)
	publisher, err := pubsub.NewPublisher(cfg)
	if err != nil {
		log.Fatalf("Error al crear publisher NATS: %v", err)
	}
	defer publisher.Close()
	log.Println("✓ Publisher NATS inicializado")

	log.Println("=== Prueba IoT Backend ejecutándose ===")
	log.Println("Esperando mensajes de sensores...")

	// Esperar señal de terminación
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("=== Cerrando Prueba IoT Backend ===")
}

// openDatabaseConnection abre una conexión a la base de datos
func openDatabaseConnection(cfg *config.Config) (*sql.DB, error) {
	dsn := cfg.GetDSN()
	db, err := sql.Open(cfg.DBDriver, dsn)
	if err != nil {
		return nil, err
	}

	// Verificar la conexión
	if err := db.Ping(); err != nil {
		return nil, err
	}

	// Configurar pool de conexiones
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)

	return db, nil
}
