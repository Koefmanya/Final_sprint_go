package main

import (
	"log"

	"go_final_project/pkg/db"
	"go_final_project/pkg/server"
)

func main() {
	cfg := server.LoadConfig()

	if err := db.Init(cfg.DBFile); err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("close db: %v", err)
		}
	}()

	if err := server.Run(cfg); err != nil {
		log.Fatal(err)
	}
}
