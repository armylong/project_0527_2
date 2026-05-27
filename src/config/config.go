package config

import (
	"os"
	"strconv"
)

type Config struct {
	ServerPort     string
	DatabasePath   string
	SeedDataPath   string
	MaxRetries     int
	CooldownPeriod int
	BatchSize      int
}

func Load() *Config {
	return &Config{
		ServerPort:     getEnv("SERVER_PORT", "8080"),
		DatabasePath:   getEnv("DATABASE_PATH", "./data/webhook.db"),
		SeedDataPath:   getEnv("SEED_DATA_PATH", "./src/seed/seed_data.go"),
		MaxRetries:     getEnvAsInt("MAX_RETRIES", 5),
		CooldownPeriod: getEnvAsInt("COOLDOWN_PERIOD", 3600),
		BatchSize:      getEnvAsInt("BATCH_SIZE", 100),
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
