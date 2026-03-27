// internal/handlers/user_handler.go
package handlers

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"golang-online-market/internal/models"
	services "golang-online-market/internal/service"
)

type UserHandler struct {
	service services.UserDB
}

func NewUserHandler(service services.UserDB) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.service.GetAllUsers()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	user, err := h.service.GetUserByID(int32(id))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	defer r.Body.Close()

	var input struct {
		Login    string  `json:"login"`
		FullName string  `json:"full_name"`
		Email    string  `json:"email"`
		Image    *string `json:"image"`
		Password string  `json:"password_hash"`
		RoleID   *int32  `json:"role_id"`
	}

	if err := json.Unmarshal(body, &input); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	user := &models.User{
		Login:     input.Login,
		FullName:  input.FullName,
		Email:     input.Email,
		Image:     input.Image,
		Password:  input.Password,
		RoleID:    input.RoleID,
		CreatedAt: time.Now(),
	}

	err := h.service.InsertUser(user)
	if err != nil {
		log.Printf("InsertUser error: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	body, _ := io.ReadAll(r.Body)
	defer r.Body.Close()

	var input struct {
		Login    string  `json:"login"`
		FullName string  `json:"full_name"`
		Email    string  `json:"email"`
		Image    *string `json:"image"`
		RoleID   *int32  `json:"role_id"`
	}

	if err := json.Unmarshal(body, &input); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	user, err := h.service.GetUserByID(int32(id))
	if err != nil {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	user.Login = input.Login
	user.FullName = input.FullName
	user.Email = input.Email
	user.Image = input.Image
	user.Image = input.Image
	user.RoleID = input.RoleID

	err = h.service.UpdateUser(user)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	err = h.service.DeleteUser(int32(id))
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
