package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"projekat/handlers"
	"projekat/model"
	"projekat/repositories"
	"projekat/services"
	"syscall"
	"time"

	"golang.org/x/time/rate"

	"github.com/gorilla/mux"
)

func main() {
	repo := repositories.NewConfigInMemRepository()
	repo.CreateConfig(model.Config{Name: "config", Version: "v0.1", Parameters: map[string]string{"key1": "value1", "key2": "value2"}})
	service := services.NewConfigService(repo)

	httpHandler := handlers.NewConfigHandler(service)
	groupHandler := handlers.NewGroupHandler(service)

	router := mux.NewRouter()

	limiter := rate.NewLimiter(rate.Every(6*time.Second), 1)
	router.Use(handlers.RateLimit(limiter))

	router.HandleFunc("/configs/id/{id}", httpHandler.GetConfigByID).Methods("GET")
	router.HandleFunc("/configs/{name}/versions", httpHandler.GetConfigVersions).Methods("GET")
	router.HandleFunc("/configs/{name}/{version}", httpHandler.GetConfig).Methods("GET")
	router.HandleFunc("/configs", httpHandler.CreateConfig).Methods("POST")
	router.HandleFunc("/configs/{name}/{version}", httpHandler.DeleteConfig).Methods("DELETE")
	router.HandleFunc("/configs", httpHandler.UpdateConfig).Methods("PUT")
	router.HandleFunc("/groups/id/{id}", groupHandler.GetGroupByID).Methods("GET")
	router.HandleFunc("/groups/{name}/{version}", groupHandler.GetGroup).Methods("GET")
	router.HandleFunc("/groups", groupHandler.CreateGroup).Methods("POST")
	router.HandleFunc("/groups/{name}/{version}", groupHandler.DeleteGroup).Methods("DELETE")
	router.HandleFunc("/groups", groupHandler.UpdateGroup).Methods("PUT")
	//helper
	router.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(10 * time.Second)
		w.Write([]byte("done"))
	}).Methods("GET")

	server := &http.Server{Addr: "0.0.0.0:8000", Handler: router}
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()
	log.Println("Server started on 0.0.0.0:8000")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("Graceful shutdown succeeded")

}
