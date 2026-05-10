package main

import (
	"projekat/repositories"
	"projekat/services"
)

func main() {
	repo := repositories.NewConfigInMemRepository()
	service := services.NewConfigService(repo)
	service.Hello()
}
