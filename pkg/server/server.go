package server

import (
	"TODO_Tracker/pkg/api"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
)

// server configuration
type Config struct {
	Port   int
	WebDir string
	DBFile string
}

func NewConfig() *Config {
	port := 7540 // default port

	if portStr := os.Getenv("TODO_PORT"); portStr != "" {
		if p, err := strconv.Atoi(portStr); err == nil {
			if p > 0 && p < 65536 {
				port = p
			} else {
				log.Printf("Port %d isn't in 1 to 65535", p)
			}
		} else {
			log.Printf("Incorrect port value '%s'. Used 7540", portStr)
		}
	}
	dbFile := "scheduler.db"
	if dbPath := os.Getenv("TODO_DBFILE"); dbPath != "" {
		dbFile = dbPath
		log.Printf("Use the route to DB from environment variable: %s", dbFile)
	}
	return &Config{
		Port:   port,
		WebDir: "./web",
		DBFile: dbFile,
	}
}

func Run(cfg *Config) error {
	// server for static files
	api.Init()
	fileServer := http.FileServer(http.Dir(cfg.WebDir))
	http.Handle("/", fileServer)

	addr := fmt.Sprintf(":%d", cfg.Port)
	log.Printf("Server launched on %d", cfg.Port)
	log.Printf("Static files is served: %s", cfg.WebDir)
	log.Printf("DB's file: %s", cfg.DBFile)
	log.Printf("For access http://localhost:%d", cfg.Port)

	return http.ListenAndServe(addr, nil)
}
