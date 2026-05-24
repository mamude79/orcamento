package config

import "os"

type Config struct {
	HTTPAddr  string
	SQLiteDSN string
	LogLevel  string
}

func Load() Config {
	return Config{
		HTTPAddr:  valueOrDefault("HTTP_ADDR", ":8080"),
		SQLiteDSN: os.Getenv("SQLITE_DSN"),
		LogLevel:  valueOrDefault("LOG_LEVEL", "info"),
	}
}

func valueOrDefault(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
