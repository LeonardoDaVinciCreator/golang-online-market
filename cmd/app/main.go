// cmd/app/main.go
package main

import (
	"log"
	"net/http"

	"golang-online-market/internal/config"
	"golang-online-market/internal/database"
	"golang-online-market/internal/handlers"
	"golang-online-market/internal/repository"
	"golang-online-market/internal/service"
)

func main() {
	cfg := config.NewConfig()

	// Подключение к БД
	db, err := database.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}

	// Создание сервиса и хендлера для юзеров
	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := handlers.NewUserHandler(userService)

	r := http.NewServeMux()

	r.HandleFunc("POST /users/register", userHandler.Register)
	r.HandleFunc("POST /users/login", userHandler.Login)

	r.HandleFunc("GET /users", userHandler.GetAllUsers)
	r.HandleFunc("GET /users/{id}", userHandler.GetUser)
	r.HandleFunc("DELETE /users/{id}", userHandler.DeleteUser)

	log.Println("Server starting on :8081")
	log.Fatal(http.ListenAndServe(":8081", r))
}
