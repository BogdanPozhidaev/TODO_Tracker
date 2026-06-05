package api

import (
	"TODO_Tracker/pkg/auth"
	"encoding/json"
	"net/http"
	"os"
)

// SigninRequest структура запроса на аутентификацию
type SigninRequest struct {
	Password string `json:"password"`
}

// SigninResponse структура ответа с токеном
type SigninResponse struct {
	Token string `json:"token,omitempty"`
	Error string `json:"error,omitempty"`
}

// SigninHandler обрабатывает POST /api/signin
func SigninHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Декодируем запрос
	var req SigninRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}

	// Получаем ожидаемый пароль из окружения
	expectedPassword := os.Getenv("TODO_PASSWORD")
	if expectedPassword == "" {
		// Если пароль не задан, аутентификация не требуется
		w.Header().Set("Content-Type", "application/json; charset=UTF-8")
		json.NewEncoder(w).Encode(SigninResponse{})
		return
	}

	// Проверяем пароль
	if req.Password != expectedPassword {
		w.Header().Set("Content-Type", "application/json; charset=UTF-8")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(SigninResponse{Error: "Invalid password"})
		return
	}

	// Генерируем JWT токен
	token, err := auth.GenerateToken(req.Password)
	if err != nil {
		sendError(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	// Отправляем токен
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	json.NewEncoder(w).Encode(SigninResponse{Token: token})
}
