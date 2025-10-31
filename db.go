package main

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

var db *sql.DB

func initDB() {
	var err error
	db, err = sql.Open("postgres", "host=localhost port=5432 user=orders_user password=secret dbname=orders_db sslmode=disable")
	if err != nil {
		log.Fatal("Не удалось открыть БД:", err)
	}

	if err = db.Ping(); err != nil {
		log.Fatal("Не удалось подключиться к БД:", err)
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS orders (
			id TEXT PRIMARY KEY,
			payload JSONB NOT NULL,
			created_at TIMESTAMPTZ DEFAULT NOW()
		)
	`)
	if err != nil {
		log.Fatal("Не удалось создать таблицу:", err)
	}
	log.Println("БД готова")
}