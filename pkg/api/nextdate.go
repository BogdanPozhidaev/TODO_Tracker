package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Константа для формата даты
const DateFormat = "20060102"

// NextDate вычисляет следующую дату для повторения задачи
// now - текущая дата (от которой ищем следующую)
// dateStr - исходная дата задачи в формате 20060102
// repeat - правило повторения
// возвращает следующую дату в формате 20060102 или ошибку
func NextDate(now time.Time, dateStr string, repeat string) (string, error) {
	// Если правило пустое - возвращаем ошибку
	if repeat == "" {
		return "", fmt.Errorf("empty repeat rule")
	}

	// Парсим исходную дату задачи
	date, err := time.Parse(DateFormat, dateStr)
	if err != nil {
		return "", fmt.Errorf("invalid date format: %s", dateStr)
	}

	// Разбираем правило на части
	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", fmt.Errorf("invalid repeat rule format")
	}

	// Обрабатываем разные типы правил
	switch parts[0] {
	case "d":
		return handleDaily(now, date, parts)
	case "y":
		return handleYearly(now, date)
	case "w":
		return handleWeekly(now, date, parts)
	case "m":
		return handleMonthly(now, date, parts)
	default:
		return "", fmt.Errorf("unsupported repeat rule: %s", parts[0])
	}
}

// handleDaily обрабатывает правило "d N" - каждый N дней
func handleDaily(now time.Time, date time.Time, parts []string) (string, error) {
	// Проверяем наличие интервала
	if len(parts) < 2 {
		return "", fmt.Errorf("missing days interval for d rule")
	}

	// Парсим интервал
	days, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", fmt.Errorf("invalid days interval: %s", parts[1])
	}

	// Проверяем допустимый диапазон
	if days < 1 || days > 400 {
		return "", fmt.Errorf("days interval must be between 1 and 400, got %d", days)
	}

	// Начинаем с исходной даты
	next := date

	// Добавляем интервал хотя бы один раз
	next = next.AddDate(0, 0, days)

	// Если все еще <= now, продолжаем добавлять
	for !next.After(now) {
		next = next.AddDate(0, 0, days)
	}

	return next.Format(DateFormat), nil
}

// handleYearly обрабатывает правило "y" - каждый год
func handleYearly(now time.Time, date time.Time) (string, error) {
	next := date

	// Добавляем один год
	next = next.AddDate(1, 0, 0)

	// Если все еще <= now, добавляем еще
	for !next.After(now) {
		next = next.AddDate(1, 0, 0)
	}

	return next.Format(DateFormat), nil
}

func handleWeekly(now time.Time, date time.Time, parts []string) (string, error) {
	// Проверяем, переданы ли дни недели (например, "w 1,3")
	if len(parts) < 2 {
		return "", fmt.Errorf("missing weekdays for w rule")
	}

	// Парсим дни недели в мапу для быстрого поиска
	dayStrs := strings.Split(parts[1], ",")
	weekdays := make(map[int]bool)

	for _, d := range dayStrs {
		day, err := strconv.Atoi(strings.TrimSpace(d))

		if err != nil || day < 1 || day > 7 {
			return "", fmt.Errorf("invalid weekday: %s", d)
		}

		goWeekday := day % 7
		weekdays[goWeekday] = true
	}

	start := now
	if date.After(now) {
		start = date
	}

	for i := 1; i <= 7; i++ {
		checkDate := start.AddDate(0, 0, i)
		if weekdays[int(checkDate.Weekday())] {
			return checkDate.Format("20060102"), nil
		}
	}

	return "", fmt.Errorf("no suitable weekday found")
}

// handleMonthly обрабатывает правило "m дни [месяцы]" - ежемесячно по дням месяца
func handleMonthly(now time.Time, date time.Time, parts []string) (string, error) {
	if len(parts) < 2 {
		return "", fmt.Errorf("missing days for m rule")
	}

	// Парсим дни месяца
	dayStrs := strings.Split(parts[1], ",")
	days := make(map[int]bool)

	for _, d := range dayStrs {
		day, err := strconv.Atoi(strings.TrimSpace(d))
		if err != nil {
			return "", fmt.Errorf("invalid day: %s", d)
		}
		// Проверяем допустимые значения: 1-31 или -1, -2
		if day < -2 || day == 0 || day > 31 {
			return "", fmt.Errorf("day must be 1-31, -1 or -2, got %d", day)
		}
		days[day] = true
	}

	// Парсим месяцы
	months := make(map[int]bool)
	if len(parts) >= 3 {
		monthStrs := strings.Split(parts[2], ",")
		for _, m := range monthStrs {
			month, err := strconv.Atoi(strings.TrimSpace(m))
			if err != nil || month < 1 || month > 12 {
				return "", fmt.Errorf("month must be 1-12, got %s", m)
			}
			months[month] = true
		}
	}

	// Начинаем поиск с даты задачи
	next := date

	// Если дата задачи меньше или равна now, начинаем поиск с now
	if !next.After(now) {
		next = now
	}

	// Ищем подходящую дату
	for i := 0; i < 400; i++ {
		checkDate := next.AddDate(0, 0, i)

		if !checkDate.After(date) {
			continue
		}

		// Проверяем месяц
		if len(months) > 0 {
			if !months[int(checkDate.Month())] {
				continue
			}
		}

		// Проверяем день
		if isDayValid(checkDate, days) {
			return checkDate.Format(DateFormat), nil
		}
	}

	return "", fmt.Errorf("no suitable date found")
}

// isDayValid проверяет подходит ли день месяца под правила
func isDayValid(checkDate time.Time, days map[int]bool) bool {
	day := checkDate.Day()
	lastDay := getLastDayOfMonth(checkDate)

	for d := range days {
		if d > 0 && day == d {
			return true
		}
		if d == -1 && day == lastDay {
			return true
		}
		if d == -2 && day == lastDay-1 {
			return true
		}
	}

	return false
}

// getLastDayOfMonth возвращает последний день месяца
func getLastDayOfMonth(t time.Time) int {
	// Переходим на первый день следующего месяца и отнимаем один день
	firstOfNextMonth := time.Date(t.Year(), t.Month()+1, 1, 0, 0, 0, 0, t.Location())
	lastOfMonth := firstOfNextMonth.AddDate(0, 0, -1)
	return lastOfMonth.Day()
}

// NextDateHandler обработчик для /api/nextdate
func NextDateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Получаем параметры из запроса
	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")

	// Проверяем обязательные параметры
	if dateStr == "" || repeat == "" {
		sendError(w, "Missing required parameters: date and repeat", http.StatusBadRequest)
		return
	}

	// Определяем текущую дату
	var now time.Time
	var err error
	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(DateFormat, nowStr)
		if err != nil {
			sendError(w, "Invalid now date format", http.StatusBadRequest)
			return
		}
	}

	// Вычисляем следующую дату
	nextDate, err := NextDate(now, dateStr, repeat)
	if err != nil {
		sendError(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Отправляем ответ
	w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
	w.Write([]byte(nextDate))
}
