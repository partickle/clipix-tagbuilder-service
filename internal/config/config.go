package config

import (
	"fmt"
	"os"
)

const defaultPort = "8080"

type Config struct {
	Port string
}

func Load() (Config, error) {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	if port == "" {
		return Config{}, fmt.Errorf("port is required")
	}

	return Config{
		Port: port,
	}, nil
}
