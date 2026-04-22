package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"

	cliphttp "github.com/partickle/clipix-tagbuilder-service/internal/http"
	"github.com/partickle/clipix-tagbuilder-service/internal/vision"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	visionClient, err := vision.NewClient(ctx)
	if err != nil {
		log.Fatalf("create vision client: %v", err)
	}
	defer visionClient.Close()

	srv, err := cliphttp.NewServer(visionClient)
	if err != nil {
		log.Fatalf("create server: %v", err)
	}

	go func() {
		<-ctx.Done()
		_ = srv.Shutdown(context.Background())
	}()

	log.Printf("tagbuilder service listening on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server stopped with error: %v", err)
	}
}
