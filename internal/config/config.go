package config

import (
	"os"
	"time"
)

// Config holds all runtime configuration for the stockpile server.
type Config struct {
	Addr         string
	AuthToken    string
	DataFile     string
	SaveInterval time.Duration
	RateLimit    int
	MaxBody      int64
}

// Default returns a config with safe default values.
func Default() Config {
	return Config{
		Addr:         getEnv("STOCKPILE_ADDR", ":8080"),
		AuthToken:    getEnv("STOCKPILE_AUTH_TOKEN", ""),
		DataFile:     getEnv("STOCKPILE_DATA_FILE", ""),
		SaveInterval: durationEnv("STOCKPILE_SAVE_INTERVAL", 30*time.Second),
		RateLimit:    intEnv("STOCKPILE_RATE_LIMIT", 100),
		MaxBody:      int64Env("STOCKPILE_MAX_BODY", 1<<20),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func intEnv(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		var i int
		for _, c := range v {
			if c >= '0' && c <= '9' {
				i = i*10 + int(c-'0')
			} else {
				return fallback
			}
		}
		return fallback
	}
	return fallback
}

func int64Env(key string, fallback int64) int64 {
	if v := os.Getenv(key); v != "" {
		var i int64
		for _, c := range v {
			if c >= '0' && c <= '9' {
				i = i*10 + int64(c-'0')
			} else {
				return fallback
			}
		}
		return i
	}
	return fallback
}

func durationEnv(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		d, err := time.ParseDuration(v)
		if err == nil {
			return d
		}
	}
	return fallback
}
