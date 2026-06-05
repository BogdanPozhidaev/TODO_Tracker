package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "modernc.org/sqlite"
)

// Глобальная переменная для хранения соединения с БД
var DB *sql.DB

// Schema содержит SQL для создания таблицы и индекса
const Schema = `
CREATE TABLE IF NOT EXISTS scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT "",
    title VARCHAR(255) NOT NULL DEFAULT "",
    comment TEXT NOT NULL DEFAULT "",
    repeat VARCHAR(128) NOT NULL DEFAULT ""
);

CREATE INDEX IF NOT EXISTS idx_scheduler_date ON scheduler(date);
`

// Task представляет структуру задачи из БД
type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

// Init инициализирует подключение к базе данных
func Init(dbFile string) error {
	_, err := os.Stat(dbFile)
	var install bool
	if err != nil {
		if os.IsNotExist(err) {
			install = true
			log.Printf("Файл базы данных %s не найден, будет создан новый", dbFile)
		} else {
			return err
		}
	}

	DB, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}

	err = DB.Ping()
	if err != nil {
		return err
	}

	if install {
		log.Println("Создание таблицы scheduler и индекса...")
		_, err = DB.Exec(Schema)
		if err != nil {
			return err
		}
		log.Println("Таблица scheduler успешно создана")
	}

	log.Printf("База данных %s успешно подключена", dbFile)
	return nil
}

// Close закрывает соединение с базой данных
func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}

// AddTask добавляет новую задачу в БД
func AddTask(task *Task) (int64, error) {
	result, err := DB.Exec(`
		INSERT INTO scheduler (date, title, comment, repeat) 
		VALUES (?, ?, ?, ?)`,
		task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

// GetTask возвращает задачу по ID
func GetTask(id string) (*Task, error) {
	task := &Task{}
	err := DB.QueryRow(`
		SELECT id, date, title, comment, repeat 
		FROM scheduler WHERE id = ?`, id).
		Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("task not found")
		}
		return nil, err
	}
	return task, nil
}

// UpdateTask обновляет существующую задачу
func UpdateTask(task *Task) error {
	result, err := DB.Exec(`
		UPDATE scheduler 
		SET date = ?, title = ?, comment = ?, repeat = ? 
		WHERE id = ?`,
		task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("task not found")
	}

	return nil
}

// DeleteTask удаляет задачу по ID
func DeleteTask(id string) error {
	result, err := DB.Exec("DELETE FROM scheduler WHERE id = ?", id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("task not found")
	}

	return nil
}

// GetTasks возвращает список задач, отсортированный по дате
func GetTasks(limit int) ([]Task, error) {
	if limit <= 0 {
		limit = 50
	}

	rows, err := DB.Query(`
		SELECT id, date, title, comment, repeat 
		FROM scheduler 
		ORDER BY date LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var task Task
		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	// Возвращаем пустой слайс вместо nil
	if tasks == nil {
		tasks = make([]Task, 0)
	}

	return tasks, nil
}

// SearchTasks ищет задачи по тексту в заголовке или комментарии
func SearchTasks(search string, limit int) ([]Task, error) {
	if limit <= 0 {
		limit = 50
	}

	searchPattern := "%" + search + "%"
	rows, err := DB.Query(`
		SELECT id, date, title, comment, repeat 
		FROM scheduler 
		WHERE title LIKE ? OR comment LIKE ?
		ORDER BY date LIMIT ?`, searchPattern, searchPattern, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var task Task
		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	if tasks == nil {
		tasks = make([]Task, 0)
	}

	return tasks, nil
}

// GetTasksByDate возвращает задачи на указанную дату
func GetTasksByDate(date string, limit int) ([]Task, error) {
	if limit <= 0 {
		limit = 50
	}

	rows, err := DB.Query(`
		SELECT id, date, title, comment, repeat 
		FROM scheduler 
		WHERE date = ? 
		ORDER BY date LIMIT ?`, date, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var task Task
		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	if tasks == nil {
		tasks = make([]Task, 0)
	}

	return tasks, nil
}

// UpdateTaskDate обновляет только дату задачи (для done)
func UpdateTaskDate(id string, newDate string) error {
	result, err := DB.Exec(`
		UPDATE scheduler 
		SET date = ? 
		WHERE id = ?`,
		newDate, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("task not found")
	}

	return nil
}
