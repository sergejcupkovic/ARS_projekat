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

func (s ConfigService) UpdateGroup(group model.ConfigGroup) error {
	return s.repo.UpdateGroup(group)
}

func (s ConfigService) DeleteGroup(name, version string) error {
	return s.repo.DeleteGroup(name, version)
}

// todo: implementiraj metode za dodavanje, brisanje, dobavljanje itd.
