package main

import (
	"log"

	"github.com/joho/godotenv"

	"gotickets/internal/config"
)

func main() {
	// .env load
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using system env")
	}

	// Config load
	cfg := config.Load()

	// Database connect
	config.ConnectDatabase(cfg)

	log.Printf("GoTickets server starting on port %s...", cfg.Port)
}