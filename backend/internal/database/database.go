// Package database opens the MySQL connection through GORM.
package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"scaffold/internal/config"
)

const (
	maxAttempts = 5
	retryDelay  = 2 * time.Second
)

// Connect opens the database, retrying a few times in case MySQL is still starting.
func Connect(cfg *config.Config) (*gorm.DB, error) {
	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		db, err := open(cfg)
		if err == nil {
			log.Printf("connected to MySQL (%s:%s, database %q)", cfg.DBHost, cfg.DBPort, cfg.DBName)
			return db, nil
		}
		lastErr = err
		log.Printf("database connection attempt %d/%d failed: %v", attempt, maxAttempts, err)
		if attempt < maxAttempts {
			time.Sleep(retryDelay)
		}
	}
	return nil, fmt.Errorf("could not connect to MySQL at %s:%s (database %q) after %d attempts: %w",
		cfg.DBHost, cfg.DBPort, cfg.DBName, maxAttempts, lastErr)
}

func open(cfg *config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	// Make sure the server really answers before we call it connected.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return db, nil
}
