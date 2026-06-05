package api

import (
	"TODO_Tracker/pkg/auth"
	"encoding/json"
	"net/http"
)

// Init регистрирует все обработчики API с middleware аутентификации
func Init() {
	// Публичный эндпоинт для входа (без аутентификации)
	http.HandleFunc("/api/signin", SigninHandler)

	// Защищенные эндпоинты с middleware
	http.HandleFunc("/api/nextdate", auth.AuthMiddleware(NextDateHandler))
	http.HandleFunc("/api/task", auth.AuthMiddleware(TaskHandler))
	http.HandleFunc("/api/tasks", auth.AuthMiddleware(TasksHandler))
	http.HandleFunc("/api/task/done", auth.AuthMiddleware(DoneHandler))
}

// sendError отправляет ошибку в формате JSON
func sendError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(Response{Error: message})
}
