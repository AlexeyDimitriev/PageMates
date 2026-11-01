package config

import (
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

type Config struct {
	HTTPAddr        string
	ShutdownTimeout time.Duration
	DatabaseURL     string
	AuthSecret      string
	AuthTokenTTL    time.Duration
}

func Load() (Config, error) {
	cfg := Config{HTTPAddr: ":8080", ShutdownTimeout: 10 * time.Second, AuthTokenTTL: 24 * time.Hour}
	if value, ok := os.LookupEnv("HTTP_ADDR"); ok {
		cfg.HTTPAddr = value
	}
	if _, _, err := net.SplitHostPort(cfg.HTTPAddr); err != nil {
		return Config{}, fmt.Errorf("invalid HTTP_ADDR: %w", err)
	}
	if value, ok := os.LookupEnv("SHUTDOWN_TIMEOUT"); ok {
		duration, err := time.ParseDuration(value)
		if err != nil || duration <= 0 {
			return Config{}, fmt.Errorf("SHUTDOWN_TIMEOUT must be a positive duration")
		}
		cfg.ShutdownTimeout = duration
	}
	var err error
	cfg.DatabaseURL, err = LoadDatabaseURL()
	if err != nil {
		return Config{}, err
	}
	cfg.AuthSecret = os.Getenv("AUTH_SECRET")
	if len(cfg.AuthSecret) < 32 {
		return Config{}, fmt.Errorf("AUTH_SECRET must contain at least 32 bytes")
	}
	if value, ok := os.LookupEnv("AUTH_TOKEN_TTL"); ok {
		duration, err := time.ParseDuration(value)
		if err != nil || duration < time.Second || duration%time.Second != 0 {
			return Config{}, fmt.Errorf("AUTH_TOKEN_TTL must be a positive whole number of seconds")
		}
		cfg.AuthTokenTTL = duration
	}
	return cfg, nil
}

func LoadDatabaseURL() (string, error) {
	value := os.Getenv("DATABASE_URL")
	if strings.TrimSpace(value) == "" {
		return "", fmt.Errorf("DATABASE_URL is required")
	}
	return value, nil
}
