package repositories

import (
	"fmt"
	"projekat/model"

	"github.com/google/uuid"
)

type ConfigInMemRepository struct {
	configs map[string]model.Config
	groups  map[string]model.ConfigGroup
}

func (r ConfigInMemRepository) buildKey(name, version string) string {
	return name + ":" + version
}

func NewConfigInMemRepository() model.ConfigRepository {
	return &ConfigInMemRepository{
		configs: make(map[string]model.Config),
		groups:  make(map[string]model.ConfigGroup),
	}
}

func copyParams(src map[string]string) map[string]string {
	if src == nil {
		return nil
	}
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func (r *ConfigInMemRepository) CreateConfig(config model.Config) error {
	key := r.buildKey(config.Name, config.Version)

	if _, exists := r.configs[key]; exists {
		return fmt.Errorf("config %s version %s already exists", config.Name, config.Version)
	}

	if config.ID == "" {
		config.ID = uuid.New().String()
	}

	config.Parameters = copyParams(config.Parameters)

	r.configs[key] = config
	return nil
}

func (r *ConfigInMemRepository) GetConfig(name, version string) (model.Config, error) {
	key := r.buildKey(name, version)

	config, exists := r.configs[key]
	if !exists {
		return model.Config{}, fmt.Errorf("config %s version %s not found", name, version)
	}

	config.Parameters = copyParams(config.Parameters)
	return config, nil
}

func (r *ConfigInMemRepository) GetConfigByID(id string) (model.Config, error) {
	for _, config := range r.configs {
		if config.ID == id {
			config.Parameters = copyParams(config.Parameters)
			return config, nil
		}
	}
	return model.Config{}, fmt.Errorf("config with ID %s not found", id)
}

func (r *ConfigInMemRepository) UpdateConfig(config model.Config) error {
	key := r.buildKey(config.Name, config.Version)

	existing, exists := r.configs[key]
	if !exists {
		return fmt.Errorf("config %s version %s not found", config.Name, config.Version)
	}

	config.ID = existing.ID
	config.Parameters = copyParams(config.Parameters)

	r.configs[key] = config
	return nil
}

func (r *ConfigInMemRepository) DeleteConfig(name, version string) error {
	key := r.buildKey(name, version)

	if _, exists := r.configs[key]; !exists {
		return fmt.Errorf("config %s version %s not found", name, version)
	}

	delete(r.configs, key)
	return nil
}
