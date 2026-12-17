package config

import (
	"errors"
	"net"
	"net/url"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	NATSURL     string
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, errors.New("could not load .env")
	}

	cfg := Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		NATSURL:     os.Getenv("NATS_URL"),
	}
	if port := os.Getenv("MSGMATE_NATS_PORT"); cfg.NATSURL == "" && port != "" {
		cfg.NATSURL = "nats://" + net.JoinHostPort("127.0.0.1", port)
	}
	if cfg.DatabaseURL != "" {
		return cfg, nil
	}

	password := os.Getenv("MSGMATE_POSTGRES_PASSWORD")
	if password == "" {
		return Config{}, errors.New("set DATABASE_URL or MSGMATE_POSTGRES_PASSWORD")
	}
	localURL := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword("msgmate", password),
		Host:     "127.0.0.1:5432",
		Path:     "/msgmate_lab",
		RawQuery: "sslmode=disable",
	}
	cfg.DatabaseURL = localURL.String()
	return cfg, nil
}
