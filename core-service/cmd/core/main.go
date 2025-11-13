package main

import (
    "context"
    "log"
    "net"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/nats-io/nats.go"
    "google.golang.org/grpc"

    pb "bnet/core/proto/bnet/virtual/v1"
    "bnet/core/internal/repository"
    service "bnet/core/internal/service"
    transport "bnet/core/internal/transport/grpc"
)

func main() {
    ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
    defer stop()

    pgURL := os.Getenv("DATABASE_URL")
    if pgURL == "" {
        log.Fatal("DATABASE_URL is required")
    }
    pool, err := pgxpool.New(ctx, pgURL)
    if err != nil {
        log.Fatalf("failed to connect to postgres: %v", err)
    }
    defer pool.Close()

    nc, err := nats.Connect(os.Getenv("NATS_URL"))
    if err != nil {
        log.Fatalf("failed to connect to nats: %v", err)
    }
    defer nc.Drain()

    repo := repository.NewPostgresVirtualNeRepository(pool)
    svc := service.NewVirtualNeService(repo)
    grpcServer := grpc.NewServer()
    pb.RegisterVirtualNeServiceServer(grpcServer, transport.NewServer(svc))

    listenAddr := getenv("GRPC_LISTEN", ":50051")
    lis, err := net.Listen("tcp", listenAddr)
    if err != nil {
        log.Fatalf("failed to listen: %v", err)
    }

    go func() {
        log.Printf("gRPC server listening on %s", listenAddr)
        if err := grpcServer.Serve(lis); err != nil {
            log.Fatalf("gRPC server error: %v", err)
        }
    }()

    <-ctx.Done()
    log.Println("shutting down gRPC server")

    shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    done := make(chan struct{})
    go func() {
        grpcServer.GracefulStop()
        close(done)
    }()

    select {
    case <-done:
    case <-shutdownCtx.Done():
        grpcServer.Stop()
    }
}

func getenv(key, fallback string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return fallback
}
