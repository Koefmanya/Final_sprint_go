package main

import (
	"log"

	"go_final_project/pkg/db"
	"go_final_project/pkg/server"
)

func main() {
	// При старте приложения открываем БД и при первом запуске создаём схему.
	if err := db.Init("scheduler.db"); err != nil {
		log.Fatal(err)
	}

	// После успешной инициализации БД запускаем HTTP-сервер.
	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}
