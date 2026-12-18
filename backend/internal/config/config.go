// Package config loads settings from the environment (.env file supported).
package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds every setting the backend needs.
type Config struct {
	AppPort        string
	FrontendOrigin string
	APIKeySecret   string
	DBHost         string
	DBPort         string
	DBUser         string
	DBPassword     string
	DBName         string
	DBMaxOpenConns int
	DBMaxIdleConns int
}

// Load reads .env (if present) and then the real environment variables.
func Load() (*Config, error) {
	// A missing .env file is fine: real environment variables still work.
	_ = godotenv.Load()

	maxOpen, err := getInt("DB_MAX_OPEN_CONNS", 25)
	if err != nil {
		return nil, err
	}
	maxIdle, err := getInt("DB_MAX_IDLE_CONNS", 5)
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		AppPort:        get("APP_PORT", "8080"),
		FrontendOrigin: get("FRONTEND_ORIGIN", "http://localhost:5173"),
		DBHost:         get("DB_HOST", "127.0.0.1"),
		DBPort:         get("DB_PORT", "3306"),
		DBUser:         get("DB_USER", ""),
		DBPassword:     get("DB_PASSWORD", ""),
		DBName:         get("DB_NAME", ""),
		DBMaxOpenConns: maxOpen,
		DBMaxIdleConns: maxIdle,
		APIKeySecret:   get("API_KEY_SECRET", ""),
	}

	if cfg.DBUser == "" || cfg.DBName == "" {
		return nil, fmt.Errorf("DB_USER and DB_NAME must be set (copy .env.example to .env)")
	}
	if cfg.APIKeySecret == "" {
		return nil, fmt.Errorf("API_KEY_SECRET must be set (see .env.example)")
	}
	return cfg, nil
}

// DSN builds the MySQL connection string. utf8mb4 keeps Khmer text intact.
func (c *Config) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName)
}

func get(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getInt(key string, fallback int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("%s must be a number, got %q", key, v)
	}
	return n, nil
}
