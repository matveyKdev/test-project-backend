package config

import (
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPAddr         string
	DatabaseURL      string
	JWTSecret        string
	TelegramBotToken string
	TokenTTL         time.Duration
	InitDataTTL      time.Duration
	DevMode          bool
}

func Load() (Config, error) {
	_ = godotenv.Load()

	cfg := Config{
		HTTPAddr:         getEnv("HTTP_ADDR", ":8080"),
		DatabaseURL:      os.Getenv("DATABASE_URL"),
		JWTSecret:        os.Getenv("JWT_SECRET"),
		TelegramBotToken: os.Getenv("TELEGRAM_BOT_TOKEN"),
	}

	var err error
	cfg.DevMode, err = parseBool("DEV_MODE", false)
	if err != nil {
		return Config{}, err
	}

	cfg.TokenTTL, err = parseDuration("TOKEN_TTL", "24h")
	if err != nil {
		return Config{}, err
	}

	cfg.InitDataTTL, err = parseDuration("INITDATA_TTL", "24h")
	if err != nil {
		return Config{}, err
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if cfg.JWTSecret == "" {
		return Config{}, errors.New("JWT_SECRET is required")
	}
	if cfg.TelegramBotToken == "" && !cfg.DevMode {
		return Config{}, errors.New("TELEGRAM_BOT_TOKEN is required")
	}

	return cfg, nil
}

func parseDuration(key, fallback string) (time.Duration, error) {
	value := getEnv(key, fallback)
	return time.ParseDuration(value)
}

func parseBool(key string, fallback bool) (bool, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}
	return strconv.ParseBool(value)
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
