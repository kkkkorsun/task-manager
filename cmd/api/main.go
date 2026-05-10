package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-url-shortener/internal/config"
	"go-url-shortener/internal/http/handlers"
	"go-url-shortener/internal/service"
	"go-url-shortener/internal/storage/postgres"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	defer pool.Close()

	linkRepository := postgres.NewLinkRepository(pool)
	linkService := service.NewLinkService(linkRepository, cfg.BaseURL)
	linkHandler := handlers.NewLinkHandler(linkService)

	server := &http.Server{
		Addr:              cfg.HTTPAddress,
		Handler:           newRouter(linkHandler),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("starting http server on %s", cfg.HTTPAddress)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server failed: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}
