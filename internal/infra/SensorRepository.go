// internal/infra/SensorRepository.go
package infra

import (
	"context"
	"database/sql"
	"encoding/json"
	"sync"
	"time"

	"github.com/napspan/prueba/internal/config"
	"github.com/napspan/prueba/internal/infra/dao"
	"github.com/napspan/prueba/internal/sensor"
)

// SensorRepository implementación del repositorio de sensores
type SensorRepository struct {
	config *config.Config
	db     *sql.DB
	mu     sync.RWMutex
	// Cache en memoria como fallback
	cache map[string]*dao.Sensor
}

// NewSensorRepository crea una nueva instancia del repositorio
func NewSensorRepository(cfg *config.Config, db *sql.DB) sensor.Repository {
	return &SensorRepository{
		config: cfg,
		db:     db,
		cache:  make(map[string]*dao.Sensor),
	}
}

// Create crea un nuevo sensor
func (r *SensorRepository) Create(ctx context.Context, s *sensor.Sensor) error {
	// Si no hay BD, usar cache
	if r.db == nil {
		return r.createInCache(s)
	}

	configJSON, err := json.Marshal(s.Config)
	if err != nil {
		return err
	}

	query := `
		INSERT INTO sensors (id, type, config, creation_ts, update_ts)
		VALUES ($1, $2, $3, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	`

	_, err = r.db.ExecContext(ctx, query, s.ID, string(s.Type), configJSON)
	return err
}

// FindByID busca un sensor por ID
func (r *SensorRepository) FindByID(ctx context.Context, id string) (*sensor.Sensor, error) {
	// Si no hay BD, usar cache
	if r.db == nil {
		return r.findByIDInCache(id)
	}

	query := `
		SELECT id, type, config
		FROM sensors
		WHERE id = $1
	`

	var sensorID, sensorType string
	var configJSON []byte

	err := r.db.QueryRowContext(ctx, query, id).Scan(&sensorID, &sensorType, &configJSON)
	if err == sql.ErrNoRows {
		return nil, sensor.ErrSensorNotFound
	}
	if err != nil {
		return nil, err
	}

	var config map[string]interface{}
	if err := json.Unmarshal(configJSON, &config); err != nil {
		return nil, err
	}

	// Obtener última lectura
	values, _ := r.getLatestValues(ctx, id)

	return &sensor.Sensor{
		ID:     sensorID,
		Type:   sensor.SensorType(sensorType),
		Config: config,
		Values: values,
	}, nil
}

// getLatestValues obtiene los últimos valores de un sensor
func (r *SensorRepository) getLatestValues(ctx context.Context, sensorID string) (map[string]interface{}, error) {
	query := `
		SELECT values
		FROM readings
		WHERE sensor_id = $1
		ORDER BY ts DESC
		LIMIT 1
	`

	var valuesJSON []byte
	err := r.db.QueryRowContext(ctx, query, sensorID).Scan(&valuesJSON)
	if err == sql.ErrNoRows {
		return make(map[string]interface{}), nil
	}
	if err != nil {
		return nil, err
	}

	var values map[string]interface{}
	if err := json.Unmarshal(valuesJSON, &values); err != nil {
		return nil, err
	}

	return values, nil
}

// FindAll obtiene todos los sensores
func (r *SensorRepository) FindAll(ctx context.Context) ([]*sensor.Sensor, error) {
	// Si no hay BD, usar cache
	if r.db == nil {
		return r.findAllInCache()
	}

	query := `
		SELECT id, type, config
		FROM sensors
		ORDER BY creation_ts DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sensors := make([]*sensor.Sensor, 0)
	for rows.Next() {
		var sensorID, sensorType string
		var configJSON []byte

		if err := rows.Scan(&sensorID, &sensorType, &configJSON); err != nil {
			continue
		}

		var config map[string]interface{}
		if err := json.Unmarshal(configJSON, &config); err != nil {
			continue
		}

		values, _ := r.getLatestValues(ctx, sensorID)

		sensors = append(sensors, &sensor.Sensor{
			ID:     sensorID,
			Type:   sensor.SensorType(sensorType),
			Config: config,
			Values: values,
		})
	}

	return sensors, nil
}

// Update actualiza un sensor completo
func (r *SensorRepository) Update(ctx context.Context, s *sensor.Sensor) error {
	// Si no hay BD, usar cache
	if r.db == nil {
		return r.updateInCache(s)
	}

	configJSON, err := json.Marshal(s.Config)
	if err != nil {
		return err
	}

	query := `
		UPDATE sensors
		SET type = $2, config = $3
		WHERE id = $1
	`

	result, err := r.db.ExecContext(ctx, query, s.ID, string(s.Type), configJSON)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return sensor.ErrSensorNotFound
	}

	return nil
}

// UpdateConfig actualiza solo la configuración de un sensor
func (r *SensorRepository) UpdateConfig(ctx context.Context, id string, config map[string]interface{}) error {
	// Si no hay BD, usar cache
	if r.db == nil {
		return r.updateConfigInCache(id, config)
	}

	configJSON, err := json.Marshal(config)
	if err != nil {
		return err
	}

	query := `
		UPDATE sensors
		SET config = $2
		WHERE id = $1
	`

	result, err := r.db.ExecContext(ctx, query, id, configJSON)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return sensor.ErrSensorNotFound
	}

	return nil
}

// UpdateValues actualiza los valores de un sensor (guarda una lectura)
func (r *SensorRepository) UpdateValues(ctx context.Context, id string, values map[string]interface{}) error {
	// Si no hay BD, usar cache
	if r.db == nil {
		return r.updateValuesInCache(id, values)
	}

	// Verificar que el sensor existe
	var exists bool
	checkQuery := `SELECT EXISTS(SELECT 1 FROM sensors WHERE id = $1)`
	if err := r.db.QueryRowContext(ctx, checkQuery, id).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return sensor.ErrSensorNotFound
	}

	// Insertar nueva lectura
	valuesJSON, err := json.Marshal(values)
	if err != nil {
		return err
	}

	insertQuery := `
		INSERT INTO readings (sensor_id, values, ts)
		VALUES ($1, $2, CURRENT_TIMESTAMP)
	`

	_, err = r.db.ExecContext(ctx, insertQuery, id, valuesJSON)
	return err
}

// Delete elimina un sensor (CASCADE eliminará sus lecturas)
func (r *SensorRepository) Delete(ctx context.Context, id string) error {
	// Si no hay BD, usar cache
	if r.db == nil {
		return r.deleteInCache(id)
	}

	query := `DELETE FROM sensors WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return sensor.ErrSensorNotFound
	}

	return nil
}

// ===== Métodos de cache (fallback cuando no hay BD) =====

func (r *SensorRepository) createInCache(s *sensor.Sensor) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	daoSensor := dao.NewSensor(s)
	r.cache[s.ID] = daoSensor
	return nil
}

func (r *SensorRepository) findByIDInCache(id string) (*sensor.Sensor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	daoSensor, exists := r.cache[id]
	if !exists {
		return nil, sensor.ErrSensorNotFound
	}
	return daoSensor.ToDomain()
}

func (r *SensorRepository) findAllInCache() ([]*sensor.Sensor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	sensors := make([]*sensor.Sensor, 0, len(r.cache))
	for _, daoSensor := range r.cache {
		domainSensor, err := daoSensor.ToDomain()
		if err != nil {
			continue
		}
		sensors = append(sensors, domainSensor)
	}
	return sensors, nil
}

func (r *SensorRepository) updateInCache(s *sensor.Sensor) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.cache[s.ID]; !exists {
		return sensor.ErrSensorNotFound
	}
	daoSensor := dao.NewSensor(s)
	daoSensor.UpdatedAt = time.Now()
	r.cache[s.ID] = daoSensor
	return nil
}

func (r *SensorRepository) updateConfigInCache(id string, config map[string]interface{}) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	daoSensor, exists := r.cache[id]
	if !exists {
		return sensor.ErrSensorNotFound
	}
	daoSensor.Config = config
	daoSensor.UpdatedAt = time.Now()
	return nil
}

func (r *SensorRepository) updateValuesInCache(id string, values map[string]interface{}) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	daoSensor, exists := r.cache[id]
	if !exists {
		return sensor.ErrSensorNotFound
	}
	daoSensor.Values = values
	daoSensor.UpdatedAt = time.Now()
	return nil
}

func (r *SensorRepository) deleteInCache(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.cache[id]; !exists {
		return sensor.ErrSensorNotFound
	}
	delete(r.cache, id)
	return nil
}
