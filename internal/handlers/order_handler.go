// internal/handlers/order_handler.go

package handlers

import (
	"encoding/json"
	"golang-online-market/internal/service"
	"net/http"
	"strconv"
	"strings"
)

type OrderHandler struct {
	service service.OrderService
}

func NewOrderHandler(service service.OrderService) *OrderHandler {
	return &OrderHandler{service: service}
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	userID, err := getSessionID(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		DeliveryAddress string `json:"delivery_address"`
		PaymentMethod   string `json:"payment_method"` // "Card" или "Cash" / безнал или ниличнка
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if req.DeliveryAddress == "" || req.PaymentMethod == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	order, err := h.service.CreateOrder(userID, req.DeliveryAddress, req.PaymentMethod)
	if err != nil {
		// проверка на правильный адрес
		if strings.Contains(err.Error(), "orders_delivery_address_check") {
			http.Error(w, "Неверный формат адреса. Пример: Россия, Московская область, Москва, ул. Тверская, д. 10", http.StatusBadRequest)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(order)
}

func (h *OrderHandler) GetUserOrders(w http.ResponseWriter, r *http.Request) {
	currentUserID, err := getSessionID(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	targetUserID := currentUserID
	if userIDStr := r.URL.Query().Get("user_id"); userIDStr != "" {
		id, err := strconv.ParseInt(userIDStr, 10, 32)
		if err != nil {
			http.Error(w, "Invalid user_id", http.StatusBadRequest)
			return
		}
		targetUserID = int32(id)
	}

	orders, err := h.service.GetUserOrdersWithItemsAsAdmin(currentUserID, targetUserID)
	if err != nil {
		if err.Error() == "access denied" {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orders)
}
