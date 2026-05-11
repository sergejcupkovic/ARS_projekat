package main

import (
	//"fmt"
	//"projekat/model"
	"projekat/repositories"
	"projekat/services"
)

func main() {
	repo := repositories.NewConfigInMemRepository()
	service := services.NewConfigService(repo)
	service.Hello()

	//test
	/*
		group := model.ConfigGroup{
			GroupName: "mygroup",
			Version:   "v1",
			Configs:   []model.Config{},
		}

		fmt.Println("Creating group...")
		err := repo.CreateGroup(group)
		fmt.Println(err)

		fmt.Println("Getting group...")
		g, err := repo.GetGroup("mygroup", "v1")
		fmt.Println(g, err)

		fmt.Println("Deleting group...")
		err = repo.DeleteGroup("mygroup", "v1")
		fmt.Println(err)

		fmt.Println("Getting deleted group...")
		g, err = repo.GetGroup("mygroup", "v1")
		fmt.Println(g, err)
	*/
}
