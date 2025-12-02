package config

import (
	"os"
	"strconv"
)

// Config holds the application configuration
type Config struct {
	RedisAddr      string
	ServerPort     string
	RateLimit      int   // Requests per window
	WindowDuration int64 // Window size in seconds
}

// LoadConfig loads configuration from environment variables with defaults
func LoadConfig() *Config {
	return &Config{
		RedisAddr:      getEnv("REDIS_ADDR", "localhost:6379"),
		ServerPort:     getEnv("SERVER_PORT", "8080"),
		RateLimit:      getEnvAsInt("RATE_LIMIT", 100),       // Default 100 reqs
		WindowDuration: getEnvAsInt64("WINDOW_DURATION", 60), // Default 60 seconds
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func getEnvAsInt(key string, fallback int) int {
	strValue := getEnv(key, "")
	if value, err := strconv.Atoi(strValue); err == nil {
		return value
	}
	return fallback
}

func getEnvAsInt64(key string, fallback int64) int64 {
	strValue := getEnv(key, "")
	if value, err := strconv.ParseInt(strValue, 10, 64); err == nil {
		return value
	}
	return fallback
}
