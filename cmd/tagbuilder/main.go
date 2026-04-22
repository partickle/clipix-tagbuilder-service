package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	visionclient "github.com/partickle/clipix-tagbuilder-service/internal/client/vision"
	"github.com/partickle/clipix-tagbuilder-service/internal/config"
	handlerhttp "github.com/partickle/clipix-tagbuilder-service/internal/handler/http"
	"github.com/partickle/clipix-tagbuilder-service/internal/service/analyzer"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("load config", "error", err.Error())
		os.Exit(1)
	}

	visionClient, err := visionclient.NewGoogleVisionClient(ctx)
	if err != nil {
		logger.Error("create vision client", "error", err.Error())
		os.Exit(1)
	}
	defer visionClient.Close()

	service := analyzer.New(visionClient)
	srv := handlerhttp.NewServer(cfg, service, logger)

	go func() {
		<-ctx.Done()
		_ = srv.Shutdown(context.Background())
	}()

	logger.Info("service started", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("server stopped with error", "error", err.Error())
		os.Exit(1)
	}
}
