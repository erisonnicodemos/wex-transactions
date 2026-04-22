package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port            string
	TreasuryBaseURL string
	TreasuryTimeout time.Duration
	DBPath          string
}

func Load() Config {
	return Config{
		Port: getEnv("PORT", "8080"),
		TreasuryBaseURL: getEnv("TREASURY_BASE_URL",
			"https://api.fiscaldata.treasury.gov/services/api/v1/accounting/od/rates_of_exchange"),
		TreasuryTimeout: getDurationEnv("TREASURY_TIMEOUT_SECONDS", 10) * time.Second,
		// :memory: = no file, no external DB — satisfies the brief's constraint.
		// Set DB_PATH to a postgres DSN in production.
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
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return time.Duration(n)
		}
	}
	return time.Duration(fallback)
}
