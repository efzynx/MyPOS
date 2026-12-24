package config

import (
	"os"
	"time"
)

type Config struct {
	Port            string
	DatabaseURL     string
	TokenSecret     string
	DummyPassword   string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
}

func Load() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return Config{
		Port:            port,
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		TokenSecret:     os.Getenv("MYPOS_TOKEN_SECRET"),
		DummyPassword:   os.Getenv("MYPOS_DUMMY_PASSWORD"),
		AccessTokenTTL:  durationEnv("MYPOS_ACCESS_TOKEN_TTL", 15*time.Minute),
		RefreshTokenTTL: durationEnv("MYPOS_REFRESH_TOKEN_TTL", 30*24*time.Hour),
	}
}

func durationEnv(name string, fallback time.Duration) time.Duration {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}
