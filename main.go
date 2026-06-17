// Config Service API.
//
// REST API for managing configs and config groups backed by Consul KV.
//
//	Schemes: http
//	Host: localhost:8080
//	BasePath: /
//	Version: 1.0
//
// swagger:meta
package main

import (
	"context"
	"fmt"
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

	"github.com/go-openapi/runtime/middleware"
	"github.com/gorilla/mux"
	"golang.org/x/time/rate"
)

func mustConnectConsul(addr string) model.ConfigRepository {
	for i := 0; i < 15; i++ {
		repo, err := repositories.NewConfigConsulRepository(addr)
		if err == nil {
			log.Printf("Connected to Consul at %s", addr)
			return repo
		}
		log.Printf("Consul not ready (%d/15): %v — retrying in 2s", i+1, err)
		time.Sleep(2 * time.Second)
	}
	log.Fatalf("Could not connect to Consul at %s after 15 attempts", addr)
	return nil
}

func main() {
	db := os.Getenv("DB")
	if db == "" {
		db = "consul"
	}
	dbPort := os.Getenv("DBPORT")
	if dbPort == "" {
		dbPort = "8500"
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	consulAddr := fmt.Sprintf("%s:%s", db, dbPort)

	repo := mustConnectConsul(consulAddr)
	service := services.NewConfigService(repo)

	httpHandler := handlers.NewConfigHandler(service)
	groupHandler := handlers.NewGroupHandler(service)

	router := mux.NewRouter()

	limiter := rate.NewLimiter(rate.Every(1*time.Second), 5)
	router.Use(handlers.RateLimit(limiter))

	router.HandleFunc("/configs/id/{id}", count(httpHandler.GetConfigByID)).Methods("GET")
	router.HandleFunc("/configs/prefix/{prefix:[^/]*}", count(httpHandler.DeleteConfigsByPrefix)).Methods("DELETE")
	router.HandleFunc("/configs/prefix/", count(httpHandler.DeleteConfigsByPrefix)).Methods("DELETE")
	router.HandleFunc("/configs/prefix/{prefix:[^/]*}", count(httpHandler.GetConfigsByPrefix)).Methods("GET")
	router.HandleFunc("/configs/prefix/", count(httpHandler.GetConfigsByPrefix)).Methods("GET")
	router.HandleFunc("/configs/{name}/versions", count(httpHandler.GetConfigVersions)).Methods("GET")
	router.HandleFunc("/configs/{name}/{version}", count(httpHandler.GetConfig)).Methods("GET")
	router.HandleFunc("/configs", count(httpHandler.CreateConfig)).Methods("POST")
	router.HandleFunc("/configs/{name}/{version}", count(httpHandler.DeleteConfig)).Methods("DELETE")
	router.HandleFunc("/configs", count(httpHandler.UpdateConfig)).Methods("PUT")
	router.HandleFunc("/groups/{name}/{version}/configs", count(httpHandler.GetConfigsByLabels)).Methods("GET")
	router.HandleFunc("/groups/{name}/{version}/configs", count(httpHandler.DeleteConfigsByLabels)).Methods("DELETE")

	router.HandleFunc("/groups/id/{id}", count(groupHandler.GetGroupByID)).Methods("GET")
	router.HandleFunc("/groups/prefix/{prefix:[^/]*}", count(groupHandler.DeleteGroupsByPrefix)).Methods("DELETE")
	router.HandleFunc("/groups/prefix/", count(groupHandler.DeleteGroupsByPrefix)).Methods("DELETE")
	router.HandleFunc("/groups/prefix/{prefix:[^/]*}", count(groupHandler.GetGroupsByPrefix)).Methods("GET")
	router.HandleFunc("/groups/prefix/", count(groupHandler.GetGroupsByPrefix)).Methods("GET")
	router.HandleFunc("/groups/{name}/versions", count(groupHandler.GetGroupVersions)).Methods("GET")
	router.HandleFunc("/groups/{name}/{version}", count(groupHandler.GetGroup)).Methods("GET")
	router.HandleFunc("/groups", count(groupHandler.CreateGroup)).Methods("POST")
	router.HandleFunc("/groups/{name}/{version}", count(groupHandler.DeleteGroup)).Methods("DELETE")
	router.HandleFunc("/groups", count(groupHandler.UpdateGroup)).Methods("PUT")

	router.HandleFunc("/swagger.yaml", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "./swagger.yaml") })

	router.Path("/metrics").Handler(metricsHandler())

	//SwaggerUI
	optionsDevelopers := middleware.SwaggerUIOpts{SpecURL: "swagger.yaml"}
	developerDocumentationHandler := middleware.SwaggerUI(optionsDevelopers, nil)
	router.Handle("/docs", developerDocumentationHandler)

	router.HandleFunc("/slow", count(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(10 * time.Second)
		w.Write([]byte("done"))
	})).Methods("GET")
	router.HandleFunc("/ping", count(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("pong"))
	})).Methods("GET")

	addr := fmt.Sprintf("0.0.0.0:%s", port)
	server := &http.Server{Addr: addr, Handler: router}
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()
	log.Printf("Server started on %s", addr)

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
