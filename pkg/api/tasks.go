package api

import (
	"TODO_Tracker/pkg/db"
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
)

// TasksResponse ответ со списком задач
type TasksResponse struct {
	Tasks []db.Task `json:"tasks"`
}

// TasksHandler обработчик для GET /api/tasks
func TasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Получаем параметр поиска из запроса
	search := r.URL.Query().Get("search")

	var tasks []db.Task
	var err error

	// Лимит по умолчанию - 50 задач
	limit := 50

	if search != "" {
		// Проверяем, является ли поисковый запрос датой в формате DD.MM.YYYY
		if isDateSearch(search) {
			// Конвертируем дату из формата DD.MM.YYYY в YYYYMMDD
			date, convErr := convertDate(search)
			if convErr == nil {
				tasks, err = db.GetTasksByDate(date, limit)
			} else {
				// Если не удалось конвертировать, ищем по тексту
				tasks, err = db.SearchTasks(search, limit)
			}
		} else {
			// Обычный текстовый поиск
			tasks, err = db.SearchTasks(search, limit)
		}
	} else {
		// Без поиска - возвращаем все задачи
		tasks, err = db.GetTasks(limit)
	}

	if err != nil {
		sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Если задач нет, возвращаем пустой массив, а не null
	if tasks == nil {
		tasks = make([]db.Task, 0)
	}

	// Отправляем ответ
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	json.NewEncoder(w).Encode(TasksResponse{Tasks: tasks})
}

// isDateSearch проверяет, является ли строка датой в формате DD.MM.YYYY
func isDateSearch(s string) bool {
	// Регулярное выражение для проверки формата DD.MM.YYYY
	match, _ := regexp.MatchString(`^\d{2}\.\d{2}\.\d{4}$`, s)
	return match
}

// convertDate конвертирует дату из формата DD.MM.YYYY в YYYYMMDD
func convertDate(dateStr string) (string, error) {
	// Разбираем дату в формате DD.MM.YYYY
	day, _ := strconv.Atoi(dateStr[0:2])
	month, _ := strconv.Atoi(dateStr[3:5])
	year, _ := strconv.Atoi(dateStr[6:10])

	// Форматируем в YYYYMMDD
	return formatDate(year, month, day), nil
}

// formatDate форматирует дату в YYYYMMDD
func formatDate(year, month, day int) string {
	return strconv.Itoa(year) +
		padNumber(month) +
		padNumber(day)
}

// padNumber добавляет ведущий ноль к числу
func padNumber(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}
