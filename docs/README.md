# Documentación Prueba

## Estructura del Proyecto

El proyecto sigue Domain-Driven Design (DDD) con las siguientes capas:

- **Domain Layer** (`internal/sensor/`): Entidades y lógica de negocio
- **Application Layer** (`internal/sensor/services/`): Casos de uso
- **Infrastructure Layer** (`internal/infra/`): Persistencia
- **I/O Layer** (`io/pubsub/`): NATS consumer/publisher

## Flujo de Datos
```
Dispositivo IoT → NATS → Consumer → Service → Repository → BD
```

## Configuración

Ver `.env.example` para las variables de entorno necesarias.

## Tests

Cada componente tiene:
- Tests unitarios (`*_test.go`)
- Benchmarks (`*_bench_test.go`)

Ejecutar con `make test` y `make bench`.
