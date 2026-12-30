package main

import (
	"context"
	"errors"
	authhandler "fintrack-api/internal/auth/handler"
	authrepo "fintrack-api/internal/auth/repository"
	authsvc "fintrack-api/internal/auth/service"
	categoryhandler "fintrack-api/internal/category/handler"
	categoryrepo "fintrack-api/internal/category/repository"
	categorysvc "fintrack-api/internal/category/service"
	goalhandler "fintrack-api/internal/goal/handler"
	goalrepo "fintrack-api/internal/goal/repository"
	goalsvc "fintrack-api/internal/goal/service"
	"fintrack-api/internal/health"
	idempotencyrepo "fintrack-api/internal/idempotency/repository"
	moneyhandler "fintrack-api/internal/money/handler"
	moneyrepo "fintrack-api/internal/money/repository"
	moneysvc "fintrack-api/internal/money/service"
	"fintrack-api/internal/platform"
	"fintrack-api/internal/platform/middleware"
	"fintrack-api/internal/platform/router"
	profilehandler "fintrack-api/internal/profile/handler"
	profilerepo "fintrack-api/internal/profile/repository"
	profilesvc "fintrack-api/internal/profile/service"
	reporthandler "fintrack-api/internal/report/handler"
	reportrepo "fintrack-api/internal/report/repository"
	reportsvc "fintrack-api/internal/report/service"
	transactionhandler "fintrack-api/internal/transaction/handler"
	transactionrepo "fintrack-api/internal/transaction/repository"
	transactionsvc "fintrack-api/internal/transaction/service"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	if err := run(logger); err != nil {
		logger.Error("application failed", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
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

	logger.Info("connected to db", "db_name", config.DB.Name, "port", config.DB.Port)

	if err := platform.RunMigrations(ctx, db); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}

	logger.Info("migrations applied successfully")

	healthHandler := health.NewHandler()

	authRepository := authrepo.NewRepository(db)
	profileRepo := profilerepo.NewRepository(db)
	profileService := profilesvc.NewService(profileRepo, authRepository)
	authService := authsvc.NewService(authRepository, logger, profileService)
	authHandler := authhandler.NewHandler(authService, logger)
	profileHandler := profilehandler.NewHandler(profileService, logger)

	categoryRepo := categoryrepo.NewRepository(db)
	categoryService := categorysvc.NewService(categoryRepo)
	categoryHandler := categoryhandler.NewHandler(categoryService, logger)

	idempotencyRepo := idempotencyrepo.NewRepository()

	reportRepo := reportrepo.NewRepository(db)
	reportService := reportsvc.NewService(reportRepo)
	reportHandler := reporthandler.NewHandler(reportService, logger)

	goalRepo := goalrepo.NewRepository(db)
	goalService := goalsvc.NewService(goalRepo)
	goalHandler := goalhandler.NewHandler(goalService, logger)

	transactionRepo := transactionrepo.NewRepository(db)
	moneyRepo := moneyrepo.NewRepository(db)
	moneyService := moneysvc.NewService(db, moneyRepo, categoryRepo, transactionRepo, idempotencyRepo, goalRepo)
	transactionService, err := transactionsvc.NewService(transactionRepo, moneyService)
	if err != nil {
		return fmt.Errorf("create transaction service: %w", err)
	}
	transactionHandler := transactionhandler.NewHandler(transactionService, logger)
	moneyHandler := moneyhandler.NewHandler(moneyService, transactionService, logger)

	handler := router.New(router.Deps{
		AdminKey:       config.Admin.Key,
		ClientIPHeader: config.HTTP.ClientIPHeader,
		Auth:           authHandler,
		Categories:     categoryHandler,
		Authenticator:  authService,
		Transactions:   transactionHandler,
		Money:          moneyHandler,
		Goals:          goalHandler,
		Reports:        reportHandler,
		Logger:         logger,
		Health:         healthHandler,
		Profiles:       profileHandler,
	})

	handler = middleware.Limits(time.Duration(config.DB.SQLTimeout)*time.Second, handler)
	handler = middleware.CORS(config.HTTP.AllowedOrigins, handler)
	handler = middleware.Logging(logger, handler)
	handler = middleware.Recover(logger, handler)
	handler = middleware.RequestID(handler)

	srv := platform.NewHTTPServer(config.HTTP, handler)

	errCh := make(chan error, 1)
	logger.Info("server listening", "port", config.HTTP.Port)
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

	logger.Info("server stopped")
	return serverErr
}
