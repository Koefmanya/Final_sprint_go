package db

import (
	"database/sql"
	"errors"
	"time"
)

var ErrTaskNotFound = errors.New("задача не найдена")

// Task описывает задачу так, как она хранится в базе и передаётся через API.
type Task struct {
	ID      string `db:"id" json:"id"`
	Date    string `db:"date" json:"date"`
	Title   string `db:"title" json:"title"`
	Comment string `db:"comment" json:"comment"`
	Repeat  string `db:"repeat" json:"repeat"`
}

// AddTask добавляет задачу в таблицу scheduler и возвращает идентификатор новой записи.
func AddTask(task *Task) (int64, error) {
	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`

	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}

// GetTask возвращает задачу по идентификатору.
func GetTask(id string) (*Task, error) {
	query := `
SELECT CAST(id AS TEXT), date, title, comment, repeat
FROM scheduler
WHERE id = ?
`

	task := &Task{}
	err := DB.QueryRow(query, id).Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		return nil, err
	}

	return task, nil
}

// UpdateTask сохраняет новые значения существующей задачи.
func UpdateTask(task *Task) error {
	query := `
UPDATE scheduler
SET date = ?, title = ?, comment = ?, repeat = ?
WHERE id = ?
`

	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrTaskNotFound
	}

	return nil
}

// UpdateDate меняет только дату выполнения существующей задачи.
func UpdateDate(next string, id string) error {
	query := `
UPDATE scheduler
SET date = ?
WHERE id = ?
`

	res, err := DB.Exec(query, next, id)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrTaskNotFound
	}

	return nil
}

// DeleteTask удаляет задачу по идентификатору.
func DeleteTask(id string) error {
	query := `DELETE FROM scheduler WHERE id = ?`

	res, err := DB.Exec(query, id)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrTaskNotFound
	}

	return nil
}

// Tasks возвращает ближайшие задачи, отсортированные по дате и идентификатору.
func Tasks(limit int) ([]*Task, error) {
	query := `
SELECT CAST(id AS TEXT), date, title, comment, repeat
FROM scheduler
ORDER BY date, id
LIMIT ?
`

	rows, err := DB.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanTasks(rows)
}

// SearchTasks ищет задачи по тексту или по точной дате в формате 02.01.2006.
func SearchTasks(search string, limit int) ([]*Task, error) {
	if date, err := time.Parse("02.01.2006", search); err == nil {
		query := `
SELECT CAST(id AS TEXT), date, title, comment, repeat
FROM scheduler
WHERE date = ?
ORDER BY date, id
LIMIT ?
`
		rows, err := DB.Query(query, date.Format("20060102"), limit)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		return scanTasks(rows)
	}

	query := `
SELECT CAST(id AS TEXT), date, title, comment, repeat
FROM scheduler
WHERE title LIKE ? OR comment LIKE ?
ORDER BY date, id
LIMIT ?
`

	pattern := "%" + search + "%"
	rows, err := DB.Query(query, pattern, pattern, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanTasks(rows)
}

// scanTasks преобразует набор строк результата SQL в список задач API.
func scanTasks(rows *sql.Rows) ([]*Task, error) {
	tasks := make([]*Task, 0)

	for rows.Next() {
		task := &Task{}
		if err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat); err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}
