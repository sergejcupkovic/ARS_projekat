package repositories

import (
	"fmt"
	"projekat/model"
	"strconv"
	"strings"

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

func parseLabels(labels string) map[string]string {
	result := make(map[string]string)
	pairs := strings.Split(labels, ";")
	for _, pair := range pairs {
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

// configs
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

func (r *ConfigInMemRepository) findNewerPatchVersion(name, version string) string {
	dotCount := strings.Count(version, ".")
	var expectedNewVersion string

	if dotCount == 0 || dotCount == 1 {
		expectedNewVersion = version + ".1"
	} else {

		lastDotIndex := strings.LastIndex(version, ".")
		basePart := version[:lastDotIndex+1]
		suffix := version[lastDotIndex+1:]

		if num, err := strconv.Atoi(suffix); err == nil {
			expectedNewVersion = fmt.Sprintf("%s%d", basePart, num+1)
		}
	}

	key := r.buildKey(name, expectedNewVersion)
	if _, exists := r.configs[key]; exists {
		return expectedNewVersion
	}

	return ""
}

func (r *ConfigInMemRepository) findNewerPatchVersionGroup(name, version string) string {
	dotCount := strings.Count(version, ".")
	var expectedNewVersion string

	if dotCount == 0 || dotCount == 1 {
		expectedNewVersion = version + ".1"
	} else {
		lastDotIndex := strings.LastIndex(version, ".")
		basePart := version[:lastDotIndex+1]
		suffix := version[lastDotIndex+1:]

		if num, err := strconv.Atoi(suffix); err == nil {
			expectedNewVersion = fmt.Sprintf("%s%d", basePart, num+1)
		}
	}

	key := r.buildKey(name, expectedNewVersion)
	if _, exists := r.groups[key]; exists {
		return expectedNewVersion
	}

	return ""
}

func (r *ConfigInMemRepository) CreateConfig(config model.Config) error {
	key := r.buildKey(config.Name, config.Version)

	if _, exists := r.configs[key]; exists {
		return fmt.Errorf("config %s version %s already exists", config.Name, config.Version)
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

func (r *ConfigInMemRepository) UpdateConfig(config model.Config) (model.Config, error) {
	oldKey := r.buildKey(config.Name, config.Version)

	_, exists := r.configs[oldKey]
	if !exists {
		return model.Config{}, fmt.Errorf("config %s version %s not found", config.Name, config.Version)
	}

	newerVersion := r.findNewerPatchVersion(config.Name, config.Version)
	if newerVersion != "" {
		return model.Config{}, fmt.Errorf("config %s version %s already has newer version %s. You must update version %s instead", config.Name, config.Version, newerVersion, newerVersion)
	}

	oldVersion := config.Version

	dotCount := strings.Count(oldVersion, ".")

	if dotCount <= 1 {

		config.Version = oldVersion + ".1"
	} else {

		lastDotIndex := strings.LastIndex(oldVersion, ".")
		basePart := oldVersion[:lastDotIndex+1]
		suffix := oldVersion[lastDotIndex+1:]

		if num, err := strconv.Atoi(suffix); err == nil {
			config.Version = fmt.Sprintf("%s%d", basePart, num+1)
		}
	}

	config.ID = uuid.New().String()
	config.Parameters = copyParams(config.Parameters)

	newKey := r.buildKey(config.Name, config.Version)
	r.configs[newKey] = config

	return config, nil
}

func (r *ConfigInMemRepository) GetConfigVersions(name string) []string {
	versions := make([]string, 0)
	for _, config := range r.configs {
		if config.Name == name {
			versions = append(versions, config.Version)
		}
	}
	return versions
}

func (r *ConfigInMemRepository) DeleteConfig(name, version string) error {
	key := r.buildKey(name, version)

	if _, exists := r.configs[key]; !exists {
		return fmt.Errorf("config %s version %s not found", name, version)
	}

	delete(r.configs, key)
	return nil
}

func (r *ConfigInMemRepository) GetConfigsByLabels(groupName, version, labels string) ([]model.Config, error) {
	group, err := r.GetGroup(groupName, version)
	if err != nil {
		return nil, err
	}

	searchLabels := parseLabels(labels)
	var matched []model.Config

	for _, config := range group.Configs {
		if matchesLabels(config.Labels, searchLabels) {
			matched = append(matched, config)
		}
	}

	return matched, nil
}

func (r *ConfigInMemRepository) DeleteConfigsByLabels(groupName, version, labels string) error {
	group, err := r.GetGroup(groupName, version)
	if err != nil {
		return err
	}

	searchLabels := parseLabels(labels)

	var remaining []model.Config
	for _, config := range group.Configs {
		if !matchesLabels(config.Labels, searchLabels) {
			remaining = append(remaining, config)
		}
	}

	group.Configs = remaining

	oldVersion := version
	dotCount := strings.Count(oldVersion, ".")

	if dotCount <= 1 {

		group.Version = oldVersion + ".1"
	} else {

		lastDotIndex := strings.LastIndex(oldVersion, ".")
		basePart := oldVersion[:lastDotIndex+1]
		suffix := oldVersion[lastDotIndex+1:]

		if num, err := strconv.Atoi(suffix); err == nil {
			group.Version = fmt.Sprintf("%s%d", basePart, num+1)
		}
	}

	group.ID = uuid.New().String()
	group.Configs = copyConfigs(group.Configs)

	newKey := r.buildKey(group.GroupName, group.Version)
	r.groups[newKey] = group
	return nil
}

// groups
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

func (r *ConfigInMemRepository) CreateGroup(group model.ConfigGroup) error {
	key := r.buildKey(group.GroupName, group.Version)

	if _, exists := r.groups[key]; exists {
		return fmt.Errorf("group %s version %s already exists", group.GroupName, group.Version)
	}

	group.Configs = copyConfigs(group.Configs)

	r.groups[key] = group
	return nil
}

func (r *ConfigInMemRepository) GetGroup(name, version string) (model.ConfigGroup, error) {
	key := r.buildKey(name, version)

	group, exists := r.groups[key]
	if !exists {
		return model.ConfigGroup{}, fmt.Errorf("group %s version %s not found", name, version)
	}

	group.Configs = copyConfigs(group.Configs)
	return group, nil
}

func (r *ConfigInMemRepository) GetGroupByID(id string) (model.ConfigGroup, error) {
	for _, group := range r.groups {
		if group.ID == id {
			group.Configs = copyConfigs(group.Configs)
			return group, nil
		}
	}
	return model.ConfigGroup{}, fmt.Errorf("group with ID %s not found", id)
}

func (r *ConfigInMemRepository) UpdateGroup(group model.ConfigGroup) (model.ConfigGroup, error) {
	oldKey := r.buildKey(group.GroupName, group.Version)

	_, exists := r.groups[oldKey]
	if !exists {
		return model.ConfigGroup{}, fmt.Errorf("group %s version %s not found", group.GroupName, group.Version)
	}

	newerVersion := r.findNewerPatchVersionGroup(group.GroupName, group.Version)
	if newerVersion != "" {
		return model.ConfigGroup{}, fmt.Errorf("group %s version %s already has newer version %s. You must update version %s instead", group.GroupName, group.Version, newerVersion, newerVersion)
	}

	oldVersion := group.Version

	dotCount := strings.Count(oldVersion, ".")

	if dotCount <= 1 {

		group.Version = oldVersion + ".1"
	} else {
		lastDotIndex := strings.LastIndex(oldVersion, ".")
		basePart := oldVersion[:lastDotIndex+1]
		suffix := oldVersion[lastDotIndex+1:]

		if num, err := strconv.Atoi(suffix); err == nil {
			group.Version = fmt.Sprintf("%s%d", basePart, num+1)
		}
	}

	group.ID = uuid.New().String()
	group.Configs = copyConfigs(group.Configs)

	newKey := r.buildKey(group.GroupName, group.Version)
	r.groups[newKey] = group
	return group, nil
}

func (r *ConfigInMemRepository) DeleteGroup(name, version string) error {
	key := r.buildKey(name, version)

	if _, exists := r.groups[key]; !exists {
		return fmt.Errorf("group %s version %s not found", name, version)
	}

	delete(r.groups, key)
	return nil
}

func (r *ConfigInMemRepository) GetGroupVersions(name string) []string {
	versions := make([]string, 0)
	for _, group := range r.groups {
		if group.GroupName == name {
			versions = append(versions, group.Version)
		}
	}
	return versions
}
