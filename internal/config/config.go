package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all application configuration.
// Values come from environment variables — no hardcoded strings in application code.
// This satisfies the "configuration externalization" requirement: different values
// per environment (dev/staging/prod) without code changes.
type Config struct {
	Port                string
	TreasuryBaseURL     string
	TreasuryTimeout     time.Duration
	DBPath              string
}

func Load() Config {
	return Config{
		Port:            getEnv("PORT", "8080"),
		TreasuryBaseURL: getEnv("TREASURY_BASE_URL",
			"https://api.fiscaldata.treasury.gov/services/api/v1/accounting/od/rates_of_exchange"),
		TreasuryTimeout: getDurationEnv("TREASURY_TIMEOUT_SECONDS", 10) * time.Second,
		// ":memory:" means SQLite in-memory — no file, no external DB.
		// Production swap: set DB_PATH to a file path or swap the repository
		// implementation for PostgreSQL. Zero application code changes required.
		DBPath: getEnv("DB_PATH", ":memory:"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getDurationEnv(key string, fallback int64) time.Duration {
	if v := os.Getenv(key); v != "" {
		if parsed, err := strconv.ParseInt(v, 10, 64); err == nil {
			return time.Duration(parsed)
		}
	}
	return time.Duration(fallback)
}
