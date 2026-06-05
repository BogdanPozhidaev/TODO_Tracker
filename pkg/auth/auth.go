package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims структура данных JWT токена
type Claims struct {
	PasswordHash string `json:"password_hash"`
	jwt.RegisteredClaims
}

// secretKey для подписи JWT
var secretKey = []byte("todo-secret-key-change-in-production")

// GenerateToken создает JWT токен на основе пароля
func GenerateToken(password string) (string, error) {
	// Если пароль не задан в окружении, аутентификация не требуется
	if password == "" {
		return "", nil
	}

	// Создаем хеш пароля для включения в токен
	hash := sha256.Sum256([]byte(password))
	passwordHash := hex.EncodeToString(hash[:])

	// Устанавливаем время жизни токена - 8 часов
	expirationTime := time.Now().Add(8 * time.Hour)

	claims := &Claims{
		PasswordHash: passwordHash,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	// Создаем токен
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secretKey)
}

// ValidateToken проверяет валидность JWT токена
func ValidateToken(tokenString string) (bool, error) {
	// Если токен пустой, аутентификация не пройдена
	if tokenString == "" {
		return false, errors.New("empty token")
	}

	// Получаем пароль из окружения
	expectedPassword := os.Getenv("TODO_PASSWORD")
	if expectedPassword == "" {
		// Если пароль не задан, аутентификация не требуется
		return true, nil
	}

	// Парсим токен
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		// Проверяем метод подписи
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return secretKey, nil
	})

	if err != nil || !token.Valid {
		return false, errors.New("invalid token")
	}

	// Проверяем, что хеш пароля в токене соответствует текущему паролю
	expectedHash := sha256.Sum256([]byte(expectedPassword))
	expectedHashStr := hex.EncodeToString(expectedHash[:])

	if claims.PasswordHash != expectedHashStr {
		return false, errors.New("password mismatch")
	}

	return true, nil
}

// AuthMiddleware создает middleware для проверки аутентификации
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Проверяем, задан ли пароль в окружении
		password := os.Getenv("TODO_PASSWORD")
		if password == "" {
			// Если пароль не задан, пропускаем запрос без аутентификации
			next(w, r)
			return
		}

		// Получаем токен из куки
		cookie, err := r.Cookie("token")
		if err != nil {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}

		// Валидируем токен
		valid, err := ValidateToken(cookie.Value)
		if err != nil || !valid {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}

		// Токен валидный, пропускаем запрос
		next(w, r)
	}
}
