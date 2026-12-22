package main

import (
	"log"

	"final_project/pkg/db"
	"final_project/pkg/server"
)

func main() {
	if err := db.Init("scheduler.db"); err != nil {
		log.Fatalf("ошибка инициализации базы данных: %v", err)
	}
	defer db.Close()

	server.Start()
}
