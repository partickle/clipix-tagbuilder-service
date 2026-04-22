package config

import (
	"os"
	"strconv"
	"time"
)

const defaultPort = "8080"
const defaultReadTimeout = 15 * time.Second
const defaultWriteTimeout = 30 * time.Second
const defaultIdleTimeout = 60 * time.Second
const defaultMaxUploadMB = 10

type Config struct {
	Port          string
	ReadTimeout   time.Duration
	WriteTimeout  time.Duration
	IdleTimeout   time.Duration
	MaxUploadSize int64
}

func Load() (Config, error) {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	maxUploadMB := defaultMaxUploadMB
	if raw := os.Getenv("MAX_UPLOAD_MB"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 {
			return Config{}, ErrInvalidEnv("MAX_UPLOAD_MB")
		}
		maxUploadMB = parsed
	}

	return Config{
		Port:          port,
		ReadTimeout:   defaultReadTimeout,
		WriteTimeout:  defaultWriteTimeout,
		IdleTimeout:   defaultIdleTimeout,
		MaxUploadSize: int64(maxUploadMB) * 1024 * 1024,
	}, nil
}
