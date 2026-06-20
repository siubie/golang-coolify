// Package config loads runtime configuration from the environment.
package config

import "os"

// Config holds the application's runtime configuration.
type Config struct {
	Port        string
	DatabaseURL string
	RedisURL    string
}

// Load reads configuration from environment variables, applying defaults.
func Load() Config {
	return Config{
		Port:        getenv("PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		RedisURL:    os.Getenv("REDIS_URL"),
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
