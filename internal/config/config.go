package config

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv string
	DBURL  string
	Port   string
	Secret string
}

func LoadConfig() (Config, error) {
	_ = godotenv.Load()
	if os.Getenv("APP_ENV") != "production" {
		if err := godotenv.Load(".env.development"); err != nil {
			slog.Warn("no .env.development file found, using environment variables")
		}
	}
	_ = godotenv.Load(".env")

	cfg := Config{
		AppEnv: os.Getenv("APP_ENV"),
		DBURL:  os.Getenv("DB_URL"),
		Port:   os.Getenv("PORT"),
		Secret: os.Getenv("SECRET"),
	}

	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	if cfg.DBURL == "" {
		return Config{}, fmt.Errorf("DB_URL is not set (see .env.development; run: make bootstrap)")
	}

	return cfg, nil
}