// Command server is the entry point of the backend.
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

	"scaffold/internal/config"
	"scaffold/internal/database"
	"scaffold/internal/router"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("database error: %v", err)
	}

	// Register your models here when you add them. Example:
	//
	//   if err := db.AutoMigrate(&models.User{}); err != nil {
	//       log.Fatalf("migration error: %v", err)
	//   }

	srv := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router.New(cfg, db),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// ctx is cancelled when the user presses Ctrl+C or the process gets SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("server listening on http://localhost:%s", cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down...")

	// Give in-flight requests up to 10 seconds to finish.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("forced shutdown: %v", err)
	}

	if sqlDB, err := db.DB(); err == nil {
		_ = sqlDB.Close()
	}
	log.Println("stopped")
}
