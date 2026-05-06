package db

import (
	"database/sql"
	"os"

	_ "modernc.org/sqlite"
)

// schema описывает таблицу задач и индекс по дате для выборок с сортировкой.
const schema = `
CREATE TABLE IF NOT EXISTS scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT "",
    title VARCHAR(255) NOT NULL DEFAULT "",
    comment TEXT NOT NULL DEFAULT "",
    repeat VARCHAR(128) NOT NULL DEFAULT ""
);

CREATE INDEX IF NOT EXISTS idx_scheduler_date ON scheduler(date);
`

// DB хранит открытое соединение, которым смогут пользоваться следующие шаги проекта.
var DB *sql.DB

func Init(dbFile string) error {
	// Разрешаем переопределить путь к файлу БД через переменную окружения.
	if envFile := os.Getenv("TODO_DBFILE"); envFile != "" {
		dbFile = envFile
	}

	_, err := os.Stat(dbFile)
	// Если файла ещё нет, после открытия БД нужно создать таблицу и индекс.
	install := err != nil
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	// Открываем SQLite-базу по выбранному пути.
	database, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}

	// Проверяем, что соединение действительно установлено.
	if err := database.Ping(); err != nil {
		_ = database.Close()
		return err
	}

	// При первом запуске накатываем начальную схему базы данных.
	if install {
		if _, err := database.Exec(schema); err != nil {
			_ = database.Close()
			return err
		}
	}

	DB = database
	return nil
}
