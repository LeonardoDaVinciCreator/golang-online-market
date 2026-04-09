// internal/config/config.go
package config

import (
	"os"
)

type Config struct {
	DatabaseURL string
}

func NewConfig() *Config {
	return &Config{
		//DatabaseURL: "postgres://postgres:postgres@localhost:5432/market?sslmode=disable",
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}
}
