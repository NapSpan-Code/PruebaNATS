// cmd/prueba-local/main.go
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
	log.Println("=== Iniciando Prueba IoT Backend (LOCAL DEV) ===")

	// Cargar configuración
	cfg := config.Load()
	log.Printf("🔍 DEBUG Config:")
	log.Printf("  DB_HOST: %s", cfg.DBHost)
	log.Printf("  DB_PORT: %s", cfg.DBPort)
	log.Printf("  DB_USER: %s", cfg.DBUser)
	log.Printf("  DB_PASSWORD: %s", cfg.DBPassword)
	log.Printf("  DB_NAME: %s", cfg.DBName)
	log.Printf("  DSN: %s", cfg.GetDSN())

	log.Printf("Configuración: DB=%s:%s, NATS=%s", cfg.DBHost, cfg.DBPort, cfg.NatsURL)

	// Abrir conexión a la base de datos
	db, err := openDatabaseConnection(cfg)
	if err != nil {
		log.Printf("⚠️  Error al conectar a la base de datos: %v", err)
		log.Println("⚠️  Continuando sin conexión a BD (usando cache en memoria)")
		db = nil
	} else {
		defer db.Close()
		log.Println("✓ Conexión a base de datos establecida")
	}

	// Crear repositorio de sensores
	sensorRepo := infra.NewSensorRepository(cfg, db)
	log.Println("✓ Repositorio de sensores inicializado")

	// Crear servicios de sensores
	sensorServices := services.NewSensorServices(cfg, sensorRepo)
	log.Println("✓ Servicios de sensores inicializados")

	// Crear consumer de NATS
	consumer, err := pubsub.NewConsumer(cfg, sensorServices)
	if err != nil {
		log.Fatalf("❌ Error al crear consumer NATS: %v", err)
	}
	defer consumer.Close()
	log.Printf("✓ Consumer NATS conectado a %s", cfg.NatsURL)

	// Crear publisher de NATS
	publisher, err := pubsub.NewPublisher(cfg)
	if err != nil {
		log.Fatalf("❌ Error al crear publisher NATS: %v", err)
	}
	defer publisher.Close()
	log.Println("✓ Publisher NATS inicializado")

	log.Println("")
	log.Println("═══════════════════════════════════════════════════")
	log.Println("   Prueba IoT Backend - MODO DESARROLLO LOCAL")
	log.Println("═══════════════════════════════════════════════════")
	log.Println("💡 Esperando mensajes de sensores...")
	log.Println("💡 Usa 'make simulate' para iniciar los simuladores")
	log.Println("═══════════════════════════════════════════════════")
	log.Println("")

	// Esperar señal de terminación
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("")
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
