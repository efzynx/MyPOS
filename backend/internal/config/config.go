package config

import (
	"os"
	"strings"
	"time"
)

type Config struct {
	Port            string
	DatabaseURL     string
	TokenSecret     string
	DummyPassword   string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	CORSOrigins     []string
	CookieSecure    bool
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
		CORSOrigins:     originsEnv(),
		CookieSecure:    os.Getenv("MYPOS_COOKIE_SECURE") == "true",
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

func originsEnv() []string {
	value := os.Getenv("MYPOS_CORS_ORIGINS")
	if value == "" {
		return []string{"http://localhost:3000", "http://127.0.0.1:3000"}
	}
	origins := []string{}
	for _, origin := range strings.Split(value, ",") {
		if trimmed := strings.TrimSpace(origin); trimmed != "" {
			origins = append(origins, trimmed)
		}
	}
	return origins
}
