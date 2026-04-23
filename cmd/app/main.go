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
	defer db.Close() // закрытие соединения при выходе

	// Создание сервиса и хендлера для юзеров
	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := handlers.NewUserHandler(userService)

	productRepo := repository.NewProductRepository(db)
	productService := service.NewProductService(productRepo, userRepo)
	productHandler := handlers.NewProductHandler(productService)

	cartRepo := repository.NewCartRepository(db)
	cartService := service.NewCartService(cartRepo, userRepo, productRepo)
	cartHandler := handlers.NewCartHandler(cartService)

	orderRepo := repository.NewOrderRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)
	orderService := service.NewOrderService(orderRepo, cartRepo, productRepo, userRepo, transactionRepo)
	orderHandler := handlers.NewOrderHandler(orderService)

	r := http.NewServeMux()

	r.HandleFunc("POST /users/register", userHandler.Register)
	r.HandleFunc("POST /users/login", userHandler.Login)

	r.HandleFunc("GET /users", userHandler.GetAllUsers)
	r.HandleFunc("GET /users/{id}", userHandler.GetUser)
	r.HandleFunc("DELETE /users/{id}", userHandler.DeleteUser)

	r.HandleFunc("POST /products", productHandler.CreateProduct) // Только админ
	// Все
	r.HandleFunc("GET /products", productHandler.GetAllProducts)
	r.HandleFunc("GET /products/{id}", productHandler.GetProduct)
	r.HandleFunc("DELETE /products/{id}", productHandler.DeleteProduct)

	r.HandleFunc("GET /cart", cartHandler.GetCart)
	r.HandleFunc("POST /cart/items", cartHandler.AddToCart)
	r.HandleFunc("PUT /cart/items/{id}", cartHandler.UpdateCartItem)
	r.HandleFunc("DELETE /cart/items/{id}", cartHandler.RemoveCartItem)
	r.HandleFunc("DELETE /cart", cartHandler.ClearCart)

	//без удаления
	r.HandleFunc("POST /orders", orderHandler.CreateOrder)
	r.HandleFunc("GET /orders", orderHandler.GetUserOrders)

	log.Println("Server starting on :8081")
	log.Fatal(http.ListenAndServe(":8081", enableCORS(r)))
}

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS") // доступные методы
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")     // доступные заголовки

		w.Header().Set("Access-Control-Allow-Credentials", "true")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
