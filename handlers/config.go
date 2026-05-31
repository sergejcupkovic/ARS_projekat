package handlers

import (
	"encoding/json"
	"net/http"
	"projekat/model"
	"projekat/services"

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

// GET U postmanu localhost:8000/configs/{name}/{version}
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

// GET U postmanu localhost:8000/configs/id/{id}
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

// POST U postmanu localhost:8000/configs
func (c *ConfigHandler) CreateConfig(w http.ResponseWriter, r *http.Request) {
	var config model.Config

	err := json.NewDecoder(r.Body).Decode(&config)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	config.ID = uuid.New().String() //bugfix 19.05

	err = c.service.CreateConfig(config)
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(config)
}

// PUT U postmanu localhost:8000/configs
func (c *ConfigHandler) UpdateConfig(w http.ResponseWriter, r *http.Request) {
	var config model.Config
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	updated, err := c.service.UpdateConfig(config)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updated)
}

// GET localhost:8000/configs/{name}/versions
func (c *ConfigHandler) GetConfigVersions(w http.ResponseWriter, r *http.Request) {
	name := mux.Vars(r)["name"]

	versions := c.service.GetConfigVersions(name)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string][]string{"versions": versions})
}

// DELETE U postmanu localhost:8000/configs/{name}/{version}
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

// GET localhost:8000/groups/{name}/{version}/configs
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

// DELETE localhost:8000/groups/{name}/{version}/configs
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

// GET localhost:8000/groups/{name}/{version}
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

// GET localhost:8000/groups/id/{id}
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

// POST localhost:8000/groups
func (h *GroupHandler) CreateGroup(w http.ResponseWriter, r *http.Request) {
	var group model.ConfigGroup

	if err := json.NewDecoder(r.Body).Decode(&group); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	group.ID = uuid.New().String() //bugfix 19.05
	for i := range group.Configs {
		group.Configs[i].ID = uuid.New().String()
	}

	if err := h.service.CreateGroup(group); err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(group)
}

// PUT localhost:8000/groups
func (h *GroupHandler) UpdateGroup(w http.ResponseWriter, r *http.Request) {
	var group model.ConfigGroup

	if err := json.NewDecoder(r.Body).Decode(&group); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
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

// GET localhost:8000/groups/{name}/versions
func (h *GroupHandler) GetGroupVersions(w http.ResponseWriter, r *http.Request) {
	name := mux.Vars(r)["name"]
	versions := h.service.GetGroupVersions(name)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string][]string{"versions": versions})
}

// DELETE localhost:8000/groups/{name}/{version}
func (h *GroupHandler) DeleteGroup(w http.ResponseWriter, r *http.Request) {
	name := mux.Vars(r)["name"]
	version := mux.Vars(r)["version"]

	if err := h.service.DeleteGroup(name, version); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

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

func (c *ConfigHandler) DeleteConfigsByPrefix(w http.ResponseWriter, r *http.Request) {
	prefix := mux.Vars(r)["prefix"]
	if err := c.service.DeleteConfigsByPrefix(prefix); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *GroupHandler) DeleteGroupsByPrefix(w http.ResponseWriter, r *http.Request) {
	prefix := mux.Vars(r)["prefix"]
	if err := h.service.DeleteGroupsByPrefix(prefix); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
