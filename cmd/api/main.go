package main

import (
	"fintrack-api/internal/platform"
	"log"
)

func main() {
	config, err := platform.LoadConfig()
	if err != nil {
		log.Fatalf("config load error: %v", err)
	}

	db, err := platform.OpenDB(&config.DB)
	if err != nil {
		log.Fatalf("db connection error: %v", err)
	}
	defer db.Close()

	log.Printf("✅ connected to DB %s on port %d", config.DB.Name, config.DB.Port)
}
