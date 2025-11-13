package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"bnet/webapp-gateway/internal/event"
	rest "bnet/webapp-gateway/internal/transport/rest"
	ws "bnet/webapp-gateway/internal/transport/websocket"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	grpcAddr := getEnv("GRPC_ADDR", "localhost:50051")
	natsURL := getEnv("NATS_URL", "nats://localhost:4222")
	httpAddr := getEnv("HTTP_ADDR", ":8080")

	handlers, err := rest.NewHandlers(grpcAddr)
	if err != nil {
		log.Fatalf("failed to create REST handlers: %v", err)
	}

	hub := ws.NewHub()
	go hub.Run()

	subscriber, err := event.NewNATSSubscriber(natsURL, hub)
	if err != nil {
		log.Fatalf("failed to create NATS subscriber: %v", err)
	}
	defer subscriber.Close()

	router := rest.NewRouter(handlers, hub)

	srv := &http.Server{
		Addr:    httpAddr,
		Handler: router,
	}

	go func() {
		log.Printf("HTTP server listening on %s", httpAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down HTTP server")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP server shutdown error: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

