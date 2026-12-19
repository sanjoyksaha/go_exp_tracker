package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/sanjoyksaha/go-expense-tracker-api/internal/database"

	"github.com/bytedance/gopkg/util/logger"
	"github.com/sanjoyksaha/go-expense-tracker-api/internal/config"
	"github.com/sanjoyksaha/go-expense-tracker-api/internal/router"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}
	//logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	//
	//if cfg.Env == "production" {
	//	gin.SetMode(gin.ReleaseMode)
	//}

	db, err := database.Connect(cfg.GetDSN())
	if err != nil {
		log.Fatalf("database connection error: %v", err)
	}
	defer db.Close()
	logger.Info("MySQL connected successfully")

	// Run database migrations.
	if err := database.RunMigrations(db); err != nil {
		logger.Error("Database migration failed", "error", err)
		return
	}

	logger.Info("Database migrations completed")

	r := router.Setup(db)

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("Starting application", "port", cfg.Port)

		if err := server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			logger.Error("Server failed", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)

	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("Server shutdown failed", "error", err)
	}

	logger.Info("Server stopped")
}
