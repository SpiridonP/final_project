package main

import ("final_project/pkg/server"
"final_project/pkg/db"
"log")

func main() {
	if err := db.Init("scheduler.db"); err != nil {
		log.Fatalf("ошибка инициализации базы данных: %v", err)
	}

	server.Start()


}
