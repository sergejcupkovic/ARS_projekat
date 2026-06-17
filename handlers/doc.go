package handlers

import "projekat/model"

// swagger:response configResponse
type configResponse struct {
	// in: body
	Body model.Config
}

// swagger:response configsResponse
type configsResponse struct {
	// in: body
	Body []model.Config
}

// swagger:response groupResponse
type groupResponse struct {
	// in: body
	Body model.ConfigGroup
}

// swagger:response groupsResponse
type groupsResponse struct {
	// in: body
	Body []model.ConfigGroup
}

// swagger:response versionsResponse
type versionsResponse struct {
	// in: body
	Body struct {
		Versions []string `json:"versions"`
	}
}

// swagger:response errorResponse
type errorResponse struct {
	// in: body
	Body string
}

// swagger:response noContent
type noContent struct{}

// Config params

// swagger:parameters getConfig deleteConfig
type configNameVersionParams struct {
	// in: path
	// required: true
	Name string `json:"name"`
	// in: path
	// required: true
	Version string `json:"version"`
}

// swagger:parameters getConfigByID
type configIDParam struct {
	// in: path
	// required: true
	ID string `json:"id"`
}

// swagger:parameters createConfig
type createConfigParams struct {
	// in:header
	// required: true
	IdempotencyKey string `json:"idempotency_key"`
	// in: body
	// required: true
	Body model.CreateConfigRequest
}

// swagger:parameters updateConfig
type updateConfigParams struct {
	// in: body
	// required: true
	Body model.UpdateConfigRequest
}

// swagger:parameters getConfigVersions
type configNameParam struct {
	// in: path
	// required: true
	Name string `json:"name"`
}

// swagger:parameters getConfigsByLabels deleteConfigsByLabels
type configsByLabelsParams struct {
	// in: path
	// required: true
	Name string `json:"name"`
	// in: path
	// required: true
	Version string `json:"version"`
	// Semicolon-separated key:value pairs e.g. env:prod;region:eu
	// in: query
	// required: true
	Labels string `json:"labels"`
}

// swagger:parameters getConfigsByPrefix deleteConfigsByPrefix
type configPrefixParam struct {
	// in: path
	// required: true
	Prefix string `json:"prefix"`
}

// Group params

// swagger:parameters getGroup deleteGroup
type groupNameVersionParams struct {
	// in: path
	// required: true
	Name string `json:"name"`
	// in: path
	// required: true
	Version string `json:"version"`
}

// swagger:parameters getGroupByID
type groupIDParam struct {
	// in: path
	// required: true
	ID string `json:"id"`
}

// swagger:parameters createGroup
type createGroupParams struct {
	// in:header
	// required: true
	IdempotencyKey string `json:"idempotency_key"`
	// in: body
	// required: true
	Body model.CreateGroupRequest
}

// swagger:parameters updateGroup
type updateGroupParams struct {
	// in: body
	// required: true
	Body model.UpdateGroupRequest
}

// swagger:parameters getGroupVersions
type groupNameParam struct {
	// in: path
	// required: true
	Name string `json:"name"`
}

// swagger:parameters getGroupsByPrefix deleteGroupsByPrefix
type groupPrefixParam struct {
	// in: path
	// required: true
	Prefix string `json:"prefix"`
}

// swagger:route GET /configs/prefix/ configs getAllConfigs
// Get all configs.
// Responses:
//   200: configsResponse
//   500: errorResponse
func _getAllConfigs() {}

// swagger:route GET /groups/prefix/ groups getAllGroups
// Get all groups.
// Responses:
//   200: groupsResponse
//   500: errorResponse
func _getAllGroups() {}

// swagger:route DELETE /configs/prefix/ configs deleteAllConfigs
// Delete all configs.
// Responses:
//   204: noContent
//   500: errorResponse
func _deleteAllConfigs() {}

// swagger:route DELETE /groups/prefix/ groups deleteAllGroups
// Delete all groups.
// Responses:
//   204: noContent
//   500: errorResponse
func _deleteAllGroups() {}
