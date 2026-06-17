package repositories

import (
	"encoding/json"
	"fmt"
	"projekat/model"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/hashicorp/consul/api"
)

const (
	configPrefix = "configs/"
	groupPrefix  = "groups/"
)

type ConfigConsulRepository struct {
	client *api.Client
	kv     *api.KV
}

func NewConfigConsulRepository(consulAddr string) (model.ConfigRepository, error) {
	cfg := api.DefaultConfig()
	cfg.Address = consulAddr

	client, err := api.NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create consul client: %w", err)
	}

	return &ConfigConsulRepository{
		client: client,
		kv:     client.KV(),
	}, nil
}

//helpers

func configKey(name, version string) string {
	return configPrefix + name + ":" + version
}

func groupKey(name, version string) string {
	return groupPrefix + name + ":" + version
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

func copyConfigs(src []model.Config) []model.Config {
	if src == nil {
		return nil
	}
	dst := make([]model.Config, len(src))
	for i, c := range src {
		c.Parameters = copyParams(c.Parameters)
		c.Labels = copyParams(c.Labels)
		dst[i] = c
	}
	return dst
}

func bumpPatchVersion(version string) string {
	dotCount := strings.Count(version, ".")
	if dotCount <= 1 {
		return version + ".1"
	}
	lastDot := strings.LastIndex(version, ".")
	base := version[:lastDot+1]
	suffix := version[lastDot+1:]
	if num, err := strconv.Atoi(suffix); err == nil {
		return fmt.Sprintf("%s%d", base, num+1)
	}
	return version + ".1"
}

func expectedNextPatch(version string) string {
	return bumpPatchVersion(version)
}

func parseLabels(labels string) map[string]string {
	result := make(map[string]string)
	for _, pair := range strings.Split(labels, ";") {
		parts := strings.Split(pair, ":")
		if len(parts) == 2 {
			result[parts[0]] = parts[1]
		}
	}
	return result
}

func matchesLabels(configLabels, searchLabels map[string]string) bool {
	for k, v := range searchLabels {
		if configLabels[k] != v {
			return false
		}
	}
	return true
}

func (r *ConfigConsulRepository) getConfig(name, version string) (model.Config, bool, error) {
	pair, _, err := r.kv.Get(configKey(name, version), nil)
	if err != nil {
		return model.Config{}, false, err
	}
	if pair == nil {
		return model.Config{}, false, nil
	}
	var cfg model.Config
	if err := json.Unmarshal(pair.Value, &cfg); err != nil {
		return model.Config{}, false, err
	}
	return cfg, true, nil
}

func (r *ConfigConsulRepository) putConfig(cfg model.Config) error {
	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	_, err = r.kv.Put(&api.KVPair{Key: configKey(cfg.Name, cfg.Version), Value: data}, nil)
	return err
}

func (r *ConfigConsulRepository) getGroup(name, version string) (model.ConfigGroup, bool, error) {
	pair, _, err := r.kv.Get(groupKey(name, version), nil)
	if err != nil {
		return model.ConfigGroup{}, false, err
	}
	if pair == nil {
		return model.ConfigGroup{}, false, nil
	}
	var g model.ConfigGroup
	if err := json.Unmarshal(pair.Value, &g); err != nil {
		return model.ConfigGroup{}, false, err
	}
	return g, true, nil
}

func (r *ConfigConsulRepository) putGroup(g model.ConfigGroup) error {
	data, err := json.Marshal(g)
	if err != nil {
		return err
	}
	_, err = r.kv.Put(&api.KVPair{Key: groupKey(g.GroupName, g.Version), Value: data}, nil)
	return err
}

//configs

func (r *ConfigConsulRepository) CreateConfig(config model.Config) error {
	_, exists, err := r.getConfig(config.Name, config.Version)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("config %s version %s already exists", config.Name, config.Version)
	}
	config.Parameters = copyParams(config.Parameters)
	return r.putConfig(config)
}

func (r *ConfigConsulRepository) GetConfig(name, version string) (model.Config, error) {
	cfg, exists, err := r.getConfig(name, version)
	if err != nil {
		return model.Config{}, err
	}
	if !exists {
		return model.Config{}, fmt.Errorf("config %s version %s not found", name, version)
	}
	cfg.Parameters = copyParams(cfg.Parameters)
	return cfg, nil
}

func (r *ConfigConsulRepository) GetConfigByID(id string) (model.Config, error) {
	pairs, _, err := r.kv.List(configPrefix, nil)
	if err != nil {
		return model.Config{}, err
	}
	for _, pair := range pairs {
		var cfg model.Config
		if err := json.Unmarshal(pair.Value, &cfg); err != nil {
			continue
		}
		if cfg.ID == id {
			cfg.Parameters = copyParams(cfg.Parameters)
			return cfg, nil
		}
	}
	return model.Config{}, fmt.Errorf("config with ID %s not found", id)
}

func (r *ConfigConsulRepository) UpdateConfig(config model.Config) (model.Config, error) {
	_, exists, err := r.getConfig(config.Name, config.Version)
	if err != nil {
		return model.Config{}, err
	}
	if !exists {
		return model.Config{}, fmt.Errorf("config %s version %s not found", config.Name, config.Version)
	}

	nextVer := expectedNextPatch(config.Version)
	_, newerExists, err := r.getConfig(config.Name, nextVer)
	if err != nil {
		return model.Config{}, err
	}
	if newerExists {
		return model.Config{}, fmt.Errorf(
			"config %s version %s already has newer version %s. You must update version %s instead",
			config.Name, config.Version, nextVer, nextVer,
		)
	}

	config.Version = bumpPatchVersion(config.Version)
	config.ID = uuid.New().String()
	config.Parameters = copyParams(config.Parameters)

	if err := r.putConfig(config); err != nil {
		return model.Config{}, err
	}
	return config, nil
}

func (r *ConfigConsulRepository) GetConfigVersions(name string) []string {
	pairs, _, err := r.kv.List(configPrefix, nil)
	if err != nil {
		return nil
	}
	versions := make([]string, 0)
	for _, pair := range pairs {
		var cfg model.Config
		if err := json.Unmarshal(pair.Value, &cfg); err != nil {
			continue
		}
		if cfg.Name == name {
			versions = append(versions, cfg.Version)
		}
	}
	return versions
}

func (r *ConfigConsulRepository) DeleteConfig(name, version string) error {
	_, exists, err := r.getConfig(name, version)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("config %s version %s not found", name, version)
	}
	_, err = r.kv.Delete(configKey(name, version), nil)
	return err
}

//labels

func (r *ConfigConsulRepository) GetConfigsByLabels(groupName, version, labels string) ([]model.Config, error) {
	group, err := r.GetGroup(groupName, version)
	if err != nil {
		return nil, err
	}
	searchLabels := parseLabels(labels)
	var matched []model.Config
	for _, cfg := range group.Configs {
		if matchesLabels(cfg.Labels, searchLabels) {
			matched = append(matched, cfg)
		}
	}
	return matched, nil
}

func (r *ConfigConsulRepository) DeleteConfigsByLabels(groupName, version, labels string) error {
	group, err := r.GetGroup(groupName, version)
	if err != nil {
		return err
	}
	searchLabels := parseLabels(labels)

	var remaining []model.Config
	for _, cfg := range group.Configs {
		if !matchesLabels(cfg.Labels, searchLabels) {
			remaining = append(remaining, cfg)
		}
	}

	group.Configs = copyConfigs(remaining)
	group.Version = bumpPatchVersion(version)
	group.ID = uuid.New().String()

	return r.putGroup(group)
}

//groups

func (r *ConfigConsulRepository) CreateGroup(group model.ConfigGroup) error {
	_, exists, err := r.getGroup(group.GroupName, group.Version)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("group %s version %s already exists", group.GroupName, group.Version)
	}
	group.Configs = copyConfigs(group.Configs)
	return r.putGroup(group)
}

func (r *ConfigConsulRepository) GetGroup(name, version string) (model.ConfigGroup, error) {
	g, exists, err := r.getGroup(name, version)
	if err != nil {
		return model.ConfigGroup{}, err
	}
	if !exists {
		return model.ConfigGroup{}, fmt.Errorf("group %s version %s not found", name, version)
	}
	g.Configs = copyConfigs(g.Configs)
	return g, nil
}

func (r *ConfigConsulRepository) GetGroupByID(id string) (model.ConfigGroup, error) {
	pairs, _, err := r.kv.List(groupPrefix, nil)
	if err != nil {
		return model.ConfigGroup{}, err
	}
	for _, pair := range pairs {
		var g model.ConfigGroup
		if err := json.Unmarshal(pair.Value, &g); err != nil {
			continue
		}
		if g.ID == id {
			g.Configs = copyConfigs(g.Configs)
			return g, nil
		}
	}
	return model.ConfigGroup{}, fmt.Errorf("group with ID %s not found", id)
}

func (r *ConfigConsulRepository) UpdateGroup(group model.ConfigGroup) (model.ConfigGroup, error) {
	_, exists, err := r.getGroup(group.GroupName, group.Version)
	if err != nil {
		return model.ConfigGroup{}, err
	}
	if !exists {
		return model.ConfigGroup{}, fmt.Errorf("group %s version %s not found", group.GroupName, group.Version)
	}

	nextVer := expectedNextPatch(group.Version)
	_, newerExists, err := r.getGroup(group.GroupName, nextVer)
	if err != nil {
		return model.ConfigGroup{}, err
	}
	if newerExists {
		return model.ConfigGroup{}, fmt.Errorf(
			"group %s version %s already has newer version %s. You must update version %s instead",
			group.GroupName, group.Version, nextVer, nextVer,
		)
	}

	group.Version = bumpPatchVersion(group.Version)
	group.ID = uuid.New().String()
	group.Configs = copyConfigs(group.Configs)

	if err := r.putGroup(group); err != nil {
		return model.ConfigGroup{}, err
	}
	return group, nil
}

func (r *ConfigConsulRepository) DeleteGroup(name, version string) error {
	_, exists, err := r.getGroup(name, version)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("group %s version %s not found", name, version)
	}
	_, err = r.kv.Delete(groupKey(name, version), nil)
	return err
}

func (r *ConfigConsulRepository) GetGroupVersions(name string) []string {
	pairs, _, err := r.kv.List(groupPrefix, nil)
	if err != nil {
		return nil
	}
	versions := make([]string, 0)
	for _, pair := range pairs {
		var g model.ConfigGroup
		if err := json.Unmarshal(pair.Value, &g); err != nil {
			continue
		}
		if g.GroupName == name {
			versions = append(versions, g.Version)
		}
	}
	return versions
}

func (r *ConfigConsulRepository) GetConfigsByPrefix(prefix string) ([]model.Config, error) {
	pairs, _, err := r.kv.List(configPrefix+prefix, nil)
	if err != nil {
		return nil, err
	}
	var configs []model.Config
	for _, pair := range pairs {
		var cfg model.Config
		if err := json.Unmarshal(pair.Value, &cfg); err != nil {
			continue
		}
		configs = append(configs, cfg)
	}
	return configs, nil
}

func (r *ConfigConsulRepository) GetGroupsByPrefix(prefix string) ([]model.ConfigGroup, error) {
	pairs, _, err := r.kv.List(groupPrefix+prefix, nil)
	if err != nil {
		return nil, err
	}
	var groups []model.ConfigGroup
	for _, pair := range pairs {
		var g model.ConfigGroup
		if err := json.Unmarshal(pair.Value, &g); err != nil {
			continue
		}
		groups = append(groups, g)
	}
	return groups, nil
}

func (r *ConfigConsulRepository) DeleteConfigsByPrefix(prefix string) error {
	_, err := r.kv.DeleteTree(configPrefix+prefix, nil)
	return err
}

func (r *ConfigConsulRepository) DeleteGroupsByPrefix(prefix string) error {
	_, err := r.kv.DeleteTree(groupPrefix+prefix, nil)
	return err
}

// Idempotency Log Methods

const idempotencyPrefix = "idempotency/"

func idempotencyKey(key string) string {
	return idempotencyPrefix + key
}

func (r *ConfigConsulRepository) SaveIdempotencyLog(log model.IdempotencyLog) error {
	data, err := json.Marshal(log)
	if err != nil {
		return fmt.Errorf("failed to marshal idempotency log: %w", err)
	}

	pair := &api.KVPair{
		Key:   idempotencyKey(log.IdempotencyKey),
		Value: data,
	}

	_, err = r.kv.Put(pair, nil)
	if err != nil {
		return fmt.Errorf("failed to save idempotency log: %w", err)
	}

	return nil
}

func (r *ConfigConsulRepository) GetIdempotencyLog(key string) (model.IdempotencyLog, error) {
	pair, _, err := r.kv.Get(idempotencyKey(key), nil)
	if err != nil {
		return model.IdempotencyLog{}, fmt.Errorf("failed to get idempotency log: %w", err)
	}

	if pair == nil {
		return model.IdempotencyLog{}, fmt.Errorf("idempotency key %s not found", key)
	}

	var log model.IdempotencyLog
	err = json.Unmarshal(pair.Value, &log)
	if err != nil {
		return model.IdempotencyLog{}, fmt.Errorf("failed to unmarshal idempotency log: %w", err)
	}

	return log, nil
}
