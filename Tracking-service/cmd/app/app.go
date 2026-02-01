package app

import (
	"fmt"
	"log"
	"net/http"
	"wheres-my-pizza/Tracking-service/internal/adapters/repositories"
	"wheres-my-pizza/Tracking-service/internal/config"
	"wheres-my-pizza/Tracking-service/internal/core/services"
	"wheres-my-pizza/Tracking-service/internal/handlers/posthandler"
	"wheres-my-pizza/Tracking-service/internal/handlers/routes"
)

func Run() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("passed config")
	userRepo, err := repositories.NewUserRepository(cfg)
	if err != nil {
		log.Fatalf("failed to init user repository %v", err)

	}

	svc := services.NewService(userRepo)

	handlers := posthandler.NewHandler(svc)

	mux := http.NewServeMux()
	routes.SetupRoutes(mux, handlers)
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal("Server error:", err)
	}
}
