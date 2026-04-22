package http

import (
	"fmt"
	stdhttp "net/http"
	"time"

	"github.com/partickle/clipix-tagbuilder-service/internal/config"
	"github.com/partickle/clipix-tagbuilder-service/internal/vision"
)

func NewServer(visionClient *vision.Client) (*stdhttp.Server, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	handler := NewHandler(visionClient)

	return &stdhttp.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}, nil
}
