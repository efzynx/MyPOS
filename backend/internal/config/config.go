package config

import "os"

type Config struct {
	Port          string
	DatabaseURL   string
	TokenSecret   string
	DummyPassword string
}

func Load() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return Config{
		Port:          port,
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		TokenSecret:   os.Getenv("MYPOS_TOKEN_SECRET"),
		DummyPassword: os.Getenv("MYPOS_DUMMY_PASSWORD"),
	}
}
