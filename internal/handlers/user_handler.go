// internal/handlers/user_handler.go
package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"golang-online-market/internal/service"
)

type UserHandler struct {
	service service.UserService
}

func NewUserHandler(service service.UserService) *UserHandler {
	return &UserHandler{service: service}
}

func setSessionCookie(w http.ResponseWriter, userID int32) {
	cookie := &http.Cookie{
		Name:     "session_id",
		Value:    strconv.Itoa(int(userID)),
		Path:     "/",
		HttpOnly: true,  // JavaScript не может прочитать эту куку (защита от XSS)
		Secure:   false, // В продакшене должно быть true (требует HTTPS). Для localhost ставим false.
		SameSite: http.SameSiteLaxMode,
		MaxAge:   3600, // 1 час
	}
	http.SetCookie(w, cookie)
}

func getSessionID(r *http.Request) (int32, error) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return 0, errors.New("unauthorized: no session cookie")
	}

	id, err := strconv.ParseInt(cookie.Value, 10, 32)
	if err != nil {
		return 0, errors.New("invalid session format")
	}

	return int32(id), nil
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Login    string `json:"login"`
		FullName string `json:"full_name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.Login == "" || req.FullName == "" || req.Email == "" || req.Password == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	user, err := h.service.Register(req.Login, req.FullName, req.Email, req.Password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}

	setSessionCookie(w, user.ID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	user, err := h.service.Login(req.Login, req.Password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	setSessionCookie(w, user.ID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func (h *UserHandler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	id, err := getSessionID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	users, err := h.service.GetAllUsers(id)
	if err != nil {
		if err.Error() == "Only admins can list all users" {
			http.Error(w, err.Error(), http.StatusForbidden) // 403 - Нет прав
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError) // 500 - ошибка БД
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	userID, err := getSessionID(r) //получение из куки
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	//кого ищем
	profileID, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	user, err := h.service.GetUserByID(userID, int32(profileID))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	err = h.service.DeleteUser(int32(id))
	if err != nil {
		http.Error(w, "Failed to delete user", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
