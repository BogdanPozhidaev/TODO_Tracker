package api

import (
	"TODO_Tracker/pkg/db"
	"encoding/json"
	"net/http"
	"time"
)

// DoneHandler обрабатывает POST /api/task/done
func DoneHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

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

	// Если нет правила повторения - удаляем задачу
	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			sendError(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		// Есть правило повторения - вычисляем следующую дату
		now := time.Now()
		nextDate, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			sendError(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Обновляем дату задачи
		if err := db.UpdateTaskDate(id, nextDate); err != nil {
			sendError(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	// Возвращаем пустой JSON при успехе
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	json.NewEncoder(w).Encode(map[string]string{})
}
