package model

type Config struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Version    string            `json:"version"`
	Parameters map[string]string `json:"parameters"`
	Labels     map[string]string `json:"labels"`
}

type ConfigGroup struct {
	ID        string   `json:"id"`
	GroupName string   `json:"group_name"`
	Version   string   `json:"version"`
	Configs   []Config `json:"configs"`
}

type ConfigRepository interface {
	CreateConfig(config Config) error
	GetConfig(name, version string) (Config, error)
	UpdateConfig(config Config) (Config, error)
	DeleteConfig(name, version string) error
	GetConfigByID(id string) (Config, error)
	GetConfigVersions(name string) []string
	GetConfigsByLabels(groupName, version, labels string) ([]Config, error)
	DeleteConfigsByLabels(groupName, version, labels string) error
	GetConfigsByPrefix(prefix string) ([]Config, error)
	DeleteConfigsByPrefix(prefix string) error

	CreateGroup(group ConfigGroup) error
	GetGroup(name, version string) (ConfigGroup, error)
	GetGroupByID(id string) (ConfigGroup, error)
	UpdateGroup(group ConfigGroup) (ConfigGroup, error)
	DeleteGroup(name, version string) error
	GetGroupVersions(name string) []string
	GetGroupsByPrefix(prefix string) ([]ConfigGroup, error)
	DeleteGroupsByPrefix(prefix string) error
}
