package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

var db *sql.DB

func connectDB() {
	connStr := "host=localhost port=5432 user=postgres password=$hojiakbar$ dbname=tashkent_rent sslmode=disable"

	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Ошибка подключения к базе:", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("База не отвечает:", err)
	}

	fmt.Println("Подключение к базе данных успешно!")
}
