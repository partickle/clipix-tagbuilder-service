package http

import (
	"fmt"
	"net/http"

	"github.com/partickle/clipix-tagbuilder-service/internal/config"
	"github.com/partickle/clipix-tagbuilder-service/internal/service/analyzer"
	"log/slog"
)

func NewServer(cfg config.Config, service analyzer.Service, logger *slog.Logger) *http.Server {
	handler := New(service, logger, cfg.MaxUploadSize)

	return &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      handler.Routes(),
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}
}
