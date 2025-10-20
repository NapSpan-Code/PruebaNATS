// internal/config/Config.go
package config

import (
	"log"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

// Config representa la configuración de la aplicación
type Config struct {
	// Base de datos
	DBDriver   string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	// NATS
	NatsURL             string
	NatsReadingsTopic   string
	NatsConfigTopic     string
	NatsResponsesTopic  string

	// Aplicación
	Port        string
	Environment string
}

// Load carga la configuración desde variables de entorno
func Load() *Config {
	// Intentar cargar .env desde varios lugares
	envPaths := []string{
		".env",                    // Directorio actual
		"../.env",                 // Un nivel arriba
		"../../.env",              // Dos niveles arriba (si estamos en cmd/prueba-local)
	}

	loaded := false
	for _, path := range envPaths {
		if err := godotenv.Load(path); err == nil {
			abs, _ := filepath.Abs(path)
			log.Printf("✓ Archivo .env cargado desde: %s", abs)
			loaded = true
			break
		}
	}

	if !loaded {
		log.Println("⚠️  No se encontró archivo .env, usando variables de entorno del sistema")
	}

	return &Config{
		// Base de datos
		DBDriver:   getEnv("DB_DRIVER", "postgres"),
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5433"), // ← Cambiar default a 5433
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "prueba"),

		// NATS
		NatsURL:            getEnv("NATS_URL", "nats://localhost:4222"),
		NatsReadingsTopic:  getEnv("NATS_READINGS_TOPIC", "sensor.readings"),
		NatsConfigTopic:    getEnv("NATS_CONFIG_TOPIC", "sensor.config"),
		NatsResponsesTopic: getEnv("NATS_RESPONSES_TOPIC", "sensor.responses"),

		// Aplicación
		Port:        getEnv("PORT", "8080"),
		Environment: getEnv("ENVIRONMENT", "development"),
	}
}

// GetDSN devuelve la cadena de conexión a la base de datos
func (c *Config) GetDSN() string {
	switch c.DBDriver {
	case "postgres":
		return "host=" + c.DBHost + " port=" + c.DBPort + " user=" + c.DBUser +
			" password=" + c.DBPassword + " dbname=" + c.DBName + " sslmode=disable"
	case "mysql":
		return c.DBUser + ":" + c.DBPassword + "@tcp(" + c.DBHost + ":" + c.DBPort + ")/" + c.DBName
	default:
		return ""
	}
}

// getEnv obtiene una variable de entorno o devuelve un valor por defecto
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
