package config

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppName string
	Port    string
	Env     string

	DBHost            string
	DBPort            string
	DBName            string
	DBUser            string
	DBPass            string
	DBMaxOpenConn     string
	DBMaxIdleConn     string
	DBConnMaxLifeTime time.Duration
	DBConnMaxIdleTime time.Duration
}

func LoadConfig() (*Config, error) {
	_ = godotenv.Load()
	cfg := &Config{
		AppName: getEnv("APP_NAME", "Expense Tracker API"),
		Port:    getEnv("APP_PORT", "8080"),
		Env:     getEnv("APP_ENV", "development"),

		DBHost: getEnv("DB_HOST", "localhost"),
		DBPort: getEnv("DB_PORT", "5432"),
		DBName: getEnv("DB_NAME", "expense_tracker"),
		DBUser: getEnv("DB_USER", "expense_tracker"),
		DBPass: getEnv("DB_PASS", "expense_tracker"),
	}

	return cfg, nil
}

func getDSN(cfg *Config) string {

	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&collation=utf8mb4_unicode_ci&loc=UTC&clientFoundRows=true",
		cfg.DBUser, cfg.DBPass, cfg.DBHost, cfg.DBPort, cfg.DBName)
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}
	return value
}
