package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Postgres     PostgresConfig
	Telegram     TelegramConfig
	Processor    ProcessorConfig
	Avito        AvitoConfig
	NeedInterval time.Duration
}

type PostgresConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type TelegramConfig struct {
	Token string
	Debug bool
}

type ProcessorConfig struct {
	Interval  time.Duration
	BatchSize int
}

type AvitoConfig struct {
	ItemURL string
}

func init() {
	_ = godotenv.Load()
}

func Load() Config {
	return Config{
		Postgres: PostgresConfig{
			Host:     env("DB_HOST", "localhost"),
			Port:     env("DB_PORT", "5432"),
			User:     env("DB_USER", "hatergotchi"),
			Password: env("DB_PASSWORD", "hatergotchi"),
			DBName:   env("DB_NAME", "hatergotchi"),
			SSLMode:  env("DB_SSLMODE", "disable"),
		},
		Telegram: TelegramConfig{
			Token: env("TELEGRAM_TOKEN", ""),
			Debug: env("TELEGRAM_DEBUG", "") == "1",
		},
		Processor: ProcessorConfig{
			Interval:  durationEnv("PROCESSOR_INTERVAL", time.Minute),
			BatchSize: intEnv("PROCESSOR_BATCH_SIZE", 100),
		},
		Avito: AvitoConfig{
			ItemURL: env("AVITO_ITEM_URL", ""),
		},
		NeedInterval: durationEnv("NEED_INTERVAL", 5*time.Minute),
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func intEnv(key string, fallback int) int {
	value, err := strconv.Atoi(env(key, ""))
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func durationEnv(key string, fallback time.Duration) time.Duration {
	seconds, err := strconv.Atoi(env(key, ""))
	if err != nil {
		return fallback
	}
	if seconds <= 0 {
		return fallback
	}
	return time.Duration(seconds) * time.Second
}
