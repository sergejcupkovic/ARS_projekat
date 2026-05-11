package main

import (
	//"fmt"
	//"projekat/model"
	"net/http"
	"projekat/handlers"
	"projekat/repositories"
	"projekat/services"

	"github.com/gorilla/mux"
)

func main() {
	repo := repositories.NewConfigInMemRepository()
	service := services.NewConfigService(repo)

	httpHandler := handlers.NewConfigHandler(service)

	router := mux.NewRouter()

	router.HandleFunc("/configs/id/{id}", httpHandler.GetConfigByID).Methods("GET")
	router.HandleFunc("/configs/{name}/{version}", httpHandler.GetConfig).Methods("GET")
	router.HandleFunc("/configs", httpHandler.CreateConfig).Methods("POST")
	router.HandleFunc("/configs/{name}/{version}", httpHandler.DeleteConfig).Methods("DELETE")
	router.HandleFunc("/configs", httpHandler.UpdateConfig).Methods("PUT")

	http.ListenAndServe("0.0.0.0:8000", router)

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
