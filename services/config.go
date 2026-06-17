package services

import (
	"fmt"
	"projekat/model"
)

type ConfigService struct {
	repo model.ConfigRepository
}

func NewConfigService(repo model.ConfigRepository) ConfigService {
	return ConfigService{
		repo: repo,
	}
}

func (s ConfigService) Hello() {
	fmt.Println("hello from config service")
}

func (s ConfigService) CreateGroup(group model.ConfigGroup) error {
	return s.repo.CreateGroup(group)
}

func (s ConfigService) GetGroup(name, version string) (model.ConfigGroup, error) {
	return s.repo.GetGroup(name, version)
}

func (s ConfigService) GetGroupByID(id string) (model.ConfigGroup, error) {
	return s.repo.GetGroupByID(id)
}

func (s ConfigService) UpdateGroup(group model.ConfigGroup) (model.ConfigGroup, error) {
	return s.repo.UpdateGroup(group)
}

func (s ConfigService) DeleteGroup(name, version string) error {
	return s.repo.DeleteGroup(name, version)
}

func (s ConfigService) GetGroupVersions(name string) []string {
	return s.repo.GetGroupVersions(name)
}

func (s ConfigService) CreateConfig(config model.Config) error {
	return s.repo.CreateConfig(config)
}

func (s ConfigService) GetConfig(name, version string) (model.Config, error) {
	return s.repo.GetConfig(name, version)
}

func (s ConfigService) GetConfigByID(id string) (model.Config, error) {
	return s.repo.GetConfigByID(id)
}

func (s ConfigService) UpdateConfig(config model.Config) (model.Config, error) {
	return s.repo.UpdateConfig(config)
}

func (s ConfigService) GetConfigVersions(name string) []string {
	return s.repo.GetConfigVersions(name)
}

func (s ConfigService) DeleteConfig(name, version string) error {
	return s.repo.DeleteConfig(name, version)
}

func (s ConfigService) GetConfigsByLabels(groupName, version, labels string) ([]model.Config, error) {
	return s.repo.GetConfigsByLabels(groupName, version, labels)
}

func (s ConfigService) DeleteConfigsByLabels(groupName, version, labels string) error {
	return s.repo.DeleteConfigsByLabels(groupName, version, labels)
}

func (s ConfigService) GetConfigsByPrefix(prefix string) ([]model.Config, error) {
	return s.repo.GetConfigsByPrefix(prefix)
}

func (s ConfigService) GetGroupsByPrefix(prefix string) ([]model.ConfigGroup, error) {
	return s.repo.GetGroupsByPrefix(prefix)
}

func (s ConfigService) DeleteConfigsByPrefix(prefix string) error {
	return s.repo.DeleteConfigsByPrefix(prefix)
}

func (s ConfigService) DeleteGroupsByPrefix(prefix string) error {
	return s.repo.DeleteGroupsByPrefix(prefix)
}

// Idempotency methods
func (s ConfigService) SaveIdempotencyLog(log model.IdempotencyLog) error {
	return s.repo.SaveIdempotencyLog(log)
}

func (s ConfigService) GetIdempotencyLog(key string) (model.IdempotencyLog, error) {
	return s.repo.GetIdempotencyLog(key)
}
