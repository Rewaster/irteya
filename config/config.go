package config

import (
	"fmt"
	"os"
)

// Config holds application configuration.
type Config struct {
	HTTPAddr     string
	DatabaseURL  string
	DatabaseHost string // database IP/host (from PG_HOST)
}

// Load reads config from environment with defaults.
// Database connection can be set either via DATABASE_URL or via PG_HOST, PG_PORT, PG_USER, PG_PASSWORD, PG_DB (from .env).
func Load() Config {
	c := Config{
		HTTPAddr:     getEnv("HTTP_ADDR", ":8080"),
		DatabaseHost: getEnv("PG_HOST", "localhost"),
	}
	if u := os.Getenv("DATABASE_URL"); u != "" {
		c.DatabaseURL = u
	} else {
		c.DatabaseURL = buildDatabaseURL(
			c.DatabaseHost,
			getEnv("PG_PORT", "5432"),
			getEnv("PG_USER", "irteya"),
			getEnv("PG_PASSWORD", "irteya"),
			getEnv("PG_DB", "irteya"),
		)
	}
	return c
}

func buildDatabaseURL(host, port, user, password, db string) string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", user, password, host, port, db)
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
