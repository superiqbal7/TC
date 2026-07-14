package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"tradieconnect/backend/internal/config"
	"tradieconnect/backend/internal/platform/database"
	"tradieconnect/backend/internal/platform/logger"
	"tradieconnect/backend/internal/server"
)

func main() {
	cfg := config.Load()
	appLogger := logger.New(cfg.App.LogLevel)

	db, err := database.OpenPostgres(cfg.Database)
	if err != nil {
		appLogger.Error("database_initialization_failed", "error", err)
		os.Exit(1)
	}
	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			appLogger.Error("database_close_failed", "error", closeErr)
		}
	}()

	apiServer := server.New(cfg, appLogger, db)

	serverErrCh := make(chan error, 1)
	go func() {
		serverErrCh <- apiServer.Start()
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		appLogger.Info("shutdown_signal_received", "signal", sig.String())
	case err := <-serverErrCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			appLogger.Error("server_stopped_with_error", "error", err)
			os.Exit(1)
		}
		return
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	if err := apiServer.Shutdown(shutdownCtx); err != nil {
		appLogger.Error("server_shutdown_failed", "error", err)
		os.Exit(1)
	}

	// Allow logger flush and connection teardown operations to complete.
	time.Sleep(50 * time.Millisecond)
	appLogger.Info("server_shutdown_complete")
}
