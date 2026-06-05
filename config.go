package main

import (
	"os"
	"strconv"
)

type Config struct {
	Port   int
	WebDir string
}

func LoadConfig() *Config {
	port := 7540 // default port
	if portStr := os.Getenv("TODO_PORT"); portStr != "" {
		if p, err := strconv.Atoi(portStr); err == nil {
			port = p
		}
	}
	return &Config{
		Port:   port,
		WebDir: "./web",
	}
}
