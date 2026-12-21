package main

import (
	"context"
	"errors"
	"fintrack-api/internal/health"
	"fintrack-api/internal/platform"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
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

	log.Printf("connected to DB %s on port %d", config.DB.Name, config.DB.Port)

	if err := platform.RunMigrations(ctx, db); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}

	log.Println("migrations applied successfully")

	healthHandler := health.NewHandler(db)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthHandler.Check)

	srv := platform.NewHTTPServer(config.HTTP, mux)

	errCh := make(chan error, 1)
	log.Printf("server listening on port %d", config.HTTP.Port)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	var serverErr error
	select {
	case <-ctx.Done():
	case err := <-errCh:
		serverErr = fmt.Errorf("http error: %w", err)
		stop()
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), time.Duration(config.HTTP.ShutdownTimeout)*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return errors.Join(serverErr, fmt.Errorf("http shutdown: %w", err))
	}

	log.Println("server stopped")
	return serverErr
}
