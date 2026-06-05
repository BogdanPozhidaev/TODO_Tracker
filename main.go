package main

import (
	"TODO_Tracker/pkg/db"
	"TODO_Tracker/pkg/server"
	"log"
)

func main() {
	cfg := server.NewConfig()

	err := db.Init(cfg.DBFile)
	if err != nil {
		log.Fatal("DB's initialize error:", err)
	}
	defer db.Close()
	log.Println("DB initialized successfully")

	if err := server.Run(cfg); err != nil {
		log.Fatal("Error server launch:", err)
	}
}
