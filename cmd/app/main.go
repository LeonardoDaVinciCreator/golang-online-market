// cmd/app/main.go
package main

import (
	"log"
	"net/http"

	"golang-online-market/internal/config"
	"golang-online-market/internal/database"
	"golang-online-market/internal/handlers"
	services "golang-online-market/internal/service"

	_ "golang-online-market/docs"
)

func main() {
	cfg := config.NewConfig()

	// Подключение к БД
	db, err := database.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}

	// Создание сервиса и хендлера для юзеров
	userService := services.NewUserService(db)
	userHandler := handlers.NewUserHandler(userService)

	r := http.NewServeMux()

	r.HandleFunc("GET /users", userHandler.GetAllUsers)
	r.HandleFunc("GET /users/{id}", userHandler.GetUser)
	r.HandleFunc("POST /users", userHandler.CreateUser)
	r.HandleFunc("PUT /users/{id}", userHandler.UpdateUser)
	r.HandleFunc("DELETE /users/{id}", userHandler.DeleteUser)

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
