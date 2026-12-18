package main

import (
	"context"
	"fintrack-api/internal/platform"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	config, err := platform.LoadConfig()
	if err != nil {
		return fmt.Errorf("config load: %w", err)
	}

	db, err := platform.OpenDB(ctx, &config.DB)
	if err != nil {
		return fmt.Errorf("db connect: %w", err)
	}
	defer db.Close()

	log.Printf("✅ connected to DB %s on port %d", config.DB.Name, config.DB.Port)

	<-ctx.Done()
	log.Println("shutting down...")
	return nil
}
