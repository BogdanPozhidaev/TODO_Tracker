package api

import (
	"TODO_Tracker/pkg/db"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// IDResponse ответ с ID созданной задачи
type IDResponse struct {
	ID int64 `json:"id"`
}

// TaskHandler главный обработчик для /api/task
func TaskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPut:
		updateTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	default:
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// deleteTaskHandler обрабатывает DELETE /api/task?id=123
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	// Получаем ID из query параметра
	id := r.URL.Query().Get("id")
	if id == "" {
		sendError(w, "id not specified", http.StatusBadRequest)
		return
	}

	// Удаляем задачу из БД
	if err := db.DeleteTask(id); err != nil {
		if err.Error() == "task not found" {
			sendError(w, "Task not found", http.StatusNotFound)
		} else {
			sendError(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	// Возвращаем пустой JSON при успехе
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	json.NewEncoder(w).Encode(map[string]string{})
}

// getTaskHandler обрабатывает GET /api/task?id=123
func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	// Получаем ID из query параметра
	id := r.URL.Query().Get("id")
	if id == "" {
		sendError(w, "id not specified", http.StatusBadRequest)
		return
	}

	// Получаем задачу из БД
	task, err := db.GetTask(id)
	if err != nil {
		if err.Error() == "task not found" {
			sendError(w, "Task not found", http.StatusNotFound)
		} else {
			sendError(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	// Отправляем ответ
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	json.NewEncoder(w).Encode(task)
}

// updateTaskHandler обрабатывает PUT /api/task
func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	// Декодируем JSON из запроса
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		sendError(w, "Invalid JSON format: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Проверяем наличие ID
	if task.ID == "" {
		sendError(w, "id is required", http.StatusBadRequest)
		return
	}

	// Проверяем обязательное поле title
	if task.Title == "" {
		sendError(w, "Title is required", http.StatusBadRequest)
		return
	}

	// Проверяем и корректируем дату
	if err := validateAndFixDate(&task); err != nil {
		sendError(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Обновляем задачу в БД
	if err := db.UpdateTask(&task); err != nil {
		if err.Error() == "task not found" {
			sendError(w, "Task not found", http.StatusNotFound)
		} else {
			sendError(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	// Возвращаем пустой JSON при успехе
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	json.NewEncoder(w).Encode(map[string]string{})
}

// addTaskHandler обрабатывает POST /api/task
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		sendError(w, "Invalid JSON format: "+err.Error(), http.StatusBadRequest)
		return
	}

	if task.Title == "" {
		sendError(w, "Title is required", http.StatusBadRequest)
		return
	}

	if err := validateAndFixDate(&task); err != nil {
		sendError(w, err.Error(), http.StatusBadRequest)
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		sendError(w, "Database error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	json.NewEncoder(w).Encode(IDResponse{ID: id})
}

// validateAndFixDate проверяет и корректирует дату задачи
func validateAndFixDate(task *db.Task) error {
	now := time.Now()
	nowDate := now.Format(DateFormat)
	today, _ := time.Parse(DateFormat, nowDate)

	if task.Date == "" {
		task.Date = nowDate
		if task.Repeat != "" {
			_, err := NextDate(now, task.Date, task.Repeat)
			if err != nil {
				return err
			}
		}
		return nil
	}

	date, err := time.Parse(DateFormat, task.Date)
	if err != nil {
		return fmt.Errorf("invalid date format: %s", task.Date)
	}

	if task.Repeat == "" {
		if date.Before(today) {
			task.Date = nowDate
		}
		return nil
	}

	nextDate, err := NextDate(now, task.Date, task.Repeat)
	if err != nil {
		return err
	}

	if date.Before(today) {
		task.Date = nextDate
	}

	return nil
}
