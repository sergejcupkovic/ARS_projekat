package model

// swagger:model Config
type Config struct {
	// The unique ID of the config
	ID string `json:"id"`
	// The name of the config
	Name string `json:"name"`
	// The version of the config
	Version string `json:"version"`
	// Key-value parameters
	Parameters map[string]string `json:"parameters"`
	// Key-value labels used for filtering
	Labels map[string]string `json:"labels"`
}

// swagger:model ConfigGroup
type ConfigGroup struct {
	// The unique ID of the group
	ID string `json:"id"`
	// The name of the group
	GroupName string `json:"group_name"`
	// The version of the group
	Version string `json:"version"`
	// Configs belonging to this group
	Configs []Config `json:"configs"`
}

// swagger:model CreateConfigRequest
type CreateConfigRequest struct {
	Name       string            `json:"name"`
	Version    string            `json:"version"`
	Parameters map[string]string `json:"parameters"`
	Labels     map[string]string `json:"labels"`
}

// swagger:model UpdateConfigRequest
type UpdateConfigRequest struct {
	Name       string            `json:"name"`
	Version    string            `json:"version"`
	Parameters map[string]string `json:"parameters"`
	Labels     map[string]string `json:"labels"`
}

// swagger:model CreateGroupRequest
type CreateGroupRequest struct {
	GroupName string   `json:"group_name"`
	Version   string   `json:"version"`
	Configs   []Config `json:"configs"`
}

// swagger:model UpdateGroupRequest
type UpdateGroupRequest struct {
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
