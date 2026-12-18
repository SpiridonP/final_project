package db

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

// Глобальный указатель на открытую базу.
var db *sql.DB

// SQL-команды для создания таблицы и индекса.
var schema = `
CREATE TABLE IF NOT EXISTS scheduler (
    id      INTEGER PRIMARY KEY AUTOINCREMENT,
    date    CHAR(8) NOT NULL DEFAULT "",
    title   VARCHAR(256) NOT NULL DEFAULT "",
    comment TEXT,
    repeat  VARCHAR(128)
);
CREATE INDEX IF NOT EXISTS idx_scheduler_date ON scheduler(date);
`

func Init(dbFile string) error {
	var err error

	db, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}

	// Схема выполняется при каждом запуске — IF NOT EXISTS делает это безопасным
	if _, err := db.Exec(schema); err != nil {
		return err
	}

	log.Println("инициализация базы:", dbFile)

	return nil
}

// DB возвращает указатель на открытую базу — пригодится pkg/api в следующем шаге.
func DB() *sql.DB {
	return db
}
