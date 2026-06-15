package handlers

import (
	"encoding/json"
	"net/http"
	"projekat/model"
	"projekat/services"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type ConfigHandler struct {
	service services.ConfigService
}

type GroupHandler struct {
	service services.ConfigService
}

func NewConfigHandler(service services.ConfigService) *ConfigHandler {
	return &ConfigHandler{
		service: service,
	}
}

func NewGroupHandler(service services.ConfigService) *GroupHandler {
	return &GroupHandler{service: service}
}

// Helper function to save idempotency log
func (c *ConfigHandler) saveIdempotencyLog(idempotencyKey, resourceID, resourceType string, data interface{}) error {
	responseJSON, err := json.Marshal(data)
	if err != nil {
		return err
	}

	log := model.IdempotencyLog{
		IdempotencyKey: idempotencyKey,
		ResourceID:     resourceID,
		ResourceType:   resourceType,
		ResponseJSON:   string(responseJSON),
		CreatedAt:      time.Now().UTC().Format(time.RFC3339),
	}

	return c.service.SaveIdempotencyLog(log)
}

// Helper function to save idempotency log for groups
func (g *GroupHandler) saveIdempotencyLog(idempotencyKey, resourceID, resourceType string, data interface{}) error {
	responseJSON, err := json.Marshal(data)
	if err != nil {
		return err
	}

	log := model.IdempotencyLog{
		IdempotencyKey: idempotencyKey,
		ResourceID:     resourceID,
		ResourceType:   resourceType,
		ResponseJSON:   string(responseJSON),
		CreatedAt:      time.Now().UTC().Format(time.RFC3339),
	}

	return g.service.SaveIdempotencyLog(log)
}

// swagger:route GET /configs/{name}/{version} configs getConfig
// Get a config by name and version.
// Responses:
//
//	200: configResponse
//	404: errorResponse
func (c *ConfigHandler) GetConfig(w http.ResponseWriter, r *http.Request) {
	name := mux.Vars(r)["name"]
	version := mux.Vars(r)["version"]

	config, err := c.service.GetConfig(name, version)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(config)
}

// swagger:route GET /configs/id/{id} configs getConfigByID
// Get a config by UUID.
// Responses:
//
//	200: configResponse
//	404: errorResponse
func (c *ConfigHandler) GetConfigByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	config, err := c.service.GetConfigByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(config)
}

// swagger:route GET /configs/prefix/{prefix} configs getConfigsByPrefix
// Get configs by key prefix.
// Responses:
//
//	200: configsResponse
//	500: errorResponse
func (c *ConfigHandler) GetConfigsByPrefix(w http.ResponseWriter, r *http.Request) {
	prefix := mux.Vars(r)["prefix"]
	configs, err := c.service.GetConfigsByPrefix(prefix)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(configs)
}

// swagger:route POST /configs configs createConfig
// Create a new config. ID is auto-generated.
// Responses:
//
//	201: configResponse
//	400: errorResponse
//	409: errorResponse
func (c *ConfigHandler) CreateConfig(w http.ResponseWriter, r *http.Request) {
	
	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		http.Error(w, "Idempotency-Key header is required", http.StatusBadRequest)
		return
	}

	
	existingLog, err := c.service.GetIdempotencyLog(idempotencyKey)
	if err == nil {
		// Log exists - return the cached response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(existingLog.ResponseJSON))
		return
	}
	
	if err.Error() != "idempotency key "+idempotencyKey+" not found" {
		http.Error(w, "Failed to check idempotency: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var req model.CreateConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	config := model.Config{
		ID:         uuid.New().String(),
		Name:       req.Name,
		Version:    req.Version,
		Parameters: req.Parameters,
		Labels:     req.Labels,
	}

	if err := c.service.CreateConfig(config); err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}


	if err := c.saveIdempotencyLog(idempotencyKey, config.ID, "config", config); err != nil {

	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(config)
}

// swagger:route PUT /configs configs updateConfig
// Update an existing config. Bumps the patch version.
// Responses:
//
//	200: configResponse
//	400: errorResponse
//	404: errorResponse
func (c *ConfigHandler) UpdateConfig(w http.ResponseWriter, r *http.Request) {
	var req model.UpdateConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	config := model.Config{
		Name:       req.Name,
		Version:    req.Version,
		Parameters: req.Parameters,
		Labels:     req.Labels,
	}

	updated, err := c.service.UpdateConfig(config)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updated)
}

// swagger:route GET /configs/{name}/versions configs getConfigVersions
// List all versions for a given config name.
// Responses:
//
//	200: versionsResponse
func (c *ConfigHandler) GetConfigVersions(w http.ResponseWriter, r *http.Request) {
	name := mux.Vars(r)["name"]

	versions := c.service.GetConfigVersions(name)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string][]string{"versions": versions})
}

// swagger:route DELETE /configs/{name}/{version} configs deleteConfig
// Delete a config by name and version.
// Responses:
//
//	204: noContent
//	404: errorResponse
func (c *ConfigHandler) DeleteConfig(w http.ResponseWriter, r *http.Request) {
	name := mux.Vars(r)["name"]
	version := mux.Vars(r)["version"]

	err := c.service.DeleteConfig(name, version)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// swagger:route GET /groups/{name}/{version}/configs configs getConfigsByLabels
// Get configs within a group filtered by labels.
// Responses:
//
//	200: configsResponse
//	404: errorResponse
func (c *ConfigHandler) GetConfigsByLabels(w http.ResponseWriter, r *http.Request) {
	name := mux.Vars(r)["name"]
	version := mux.Vars(r)["version"]
	labels := r.URL.Query().Get("labels")

	config, err := c.service.GetConfigsByLabels(name, version, labels)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(config)
}

// swagger:route DELETE /configs/prefix/{prefix} configs deleteConfigsByPrefix
// Delete configs by key prefix.
// Responses:
//
//	204: noContent
//	500: errorResponse
func (c *ConfigHandler) DeleteConfigsByPrefix(w http.ResponseWriter, r *http.Request) {
	prefix := mux.Vars(r)["prefix"]
	if err := c.service.DeleteConfigsByPrefix(prefix); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// swagger:route DELETE /groups/{name}/{version}/configs configs deleteConfigsByLabels
// Delete configs within a group filtered by labels.
// Responses:
//
//	204: noContent
//	404: errorResponse
func (c *ConfigHandler) DeleteConfigsByLabels(w http.ResponseWriter, r *http.Request) {
	name := mux.Vars(r)["name"]
	version := mux.Vars(r)["version"]
	labels := r.URL.Query().Get("labels")

	err := c.service.DeleteConfigsByLabels(name, version, labels)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// swagger:route GET /groups/{name}/{version} groups getGroup
// Get a group by name and version.
// Responses:
//
//	200: groupResponse
//	404: errorResponse
func (h *GroupHandler) GetGroup(w http.ResponseWriter, r *http.Request) {
	name := mux.Vars(r)["name"]
	version := mux.Vars(r)["version"]

	group, err := h.service.GetGroup(name, version)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(group)
}

// swagger:route GET /groups/id/{id} groups getGroupByID
// Get a group by UUID.
// Responses:
//
//	200: groupResponse
//	404: errorResponse
func (h *GroupHandler) GetGroupByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	group, err := h.service.GetGroupByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(group)
}

// swagger:route POST /groups groups createGroup
// Create a new config group. IDs are auto-generated.
// Responses:
//
//	201: groupResponse
//	400: errorResponse
//	409: errorResponse
func (h *GroupHandler) CreateGroup(w http.ResponseWriter, r *http.Request) {
	
	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		http.Error(w, "Idempotency-Key header is required", http.StatusBadRequest)
		return
	}

	
	existingLog, err := h.service.GetIdempotencyLog(idempotencyKey)
	if err == nil {
		// Log exists - return the cached response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(existingLog.ResponseJSON))
		return
	}
	
	if err.Error() != "idempotency key "+idempotencyKey+" not found" {
		http.Error(w, "Failed to check idempotency: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var req model.CreateGroupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	group := model.ConfigGroup{
		ID:        uuid.New().String(),
		GroupName: req.GroupName,
		Version:   req.Version,
		Configs:   req.Configs,
	}
	for i := range group.Configs {
		group.Configs[i].ID = uuid.New().String()
	}

	if err := h.service.CreateGroup(group); err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}

	
	if err := h.saveIdempotencyLog(idempotencyKey, group.ID, "group", group); err != nil {
		
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(group)
}

// swagger:route PUT /groups groups updateGroup
// Update an existing group. Bumps the patch version.
// Responses:
//
//	200: groupResponse
//	400: errorResponse
//	404: errorResponse
func (h *GroupHandler) UpdateGroup(w http.ResponseWriter, r *http.Request) {
	var req model.UpdateGroupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	group := model.ConfigGroup{
		GroupName: req.GroupName,
		Version:   req.Version,
		Configs:   req.Configs,
	}
	for i := range group.Configs {
		group.Configs[i].ID = uuid.New().String()
	}

	updated, err := h.service.UpdateGroup(group)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updated)
}

// swagger:route GET /groups/{name}/versions groups getGroupVersions
// List all versions for a given group name.
// Responses:
//
//	200: versionsResponse
func (h *GroupHandler) GetGroupVersions(w http.ResponseWriter, r *http.Request) {
	name := mux.Vars(r)["name"]
	versions := h.service.GetGroupVersions(name)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string][]string{"versions": versions})
}

// swagger:route DELETE /groups/{name}/{version} groups deleteGroup
// Delete a group by name and version.
// Responses:
//
//	204: noContent
//	404: errorResponse
func (h *GroupHandler) DeleteGroup(w http.ResponseWriter, r *http.Request) {
	name := mux.Vars(r)["name"]
	version := mux.Vars(r)["version"]

	if err := h.service.DeleteGroup(name, version); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// swagger:route GET /groups/prefix/{prefix} groups getGroupsByPrefix
// Get groups by key prefix.
// Responses:
//
//	200: groupsResponse
//	500: errorResponse
func (h *GroupHandler) GetGroupsByPrefix(w http.ResponseWriter, r *http.Request) {
	prefix := mux.Vars(r)["prefix"]
	groups, err := h.service.GetGroupsByPrefix(prefix)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(groups)
}

// swagger:route DELETE /groups/prefix/{prefix} groups deleteGroupsByPrefix
// Delete groups by key prefix.
// Responses:
//
//	204: noContent
//	500: errorResponse
func (h *GroupHandler) DeleteGroupsByPrefix(w http.ResponseWriter, r *http.Request) {
	prefix := mux.Vars(r)["prefix"]
	if err := h.service.DeleteGroupsByPrefix(prefix); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
