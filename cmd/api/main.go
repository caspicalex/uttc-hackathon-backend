package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"uttc/hackathon/internal/config"
	database "uttc/hackathon/internal/db"
	internalserver "uttc/hackathon/internal/server"
)

func main() {
	log.Println("[START] main")
	cfg := config.Load()
	log.Printf("[CONFIG] HTTPAddress=%s", cfg.HTTPAddress)

	startupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	log.Println("[DB] Opening MySQL...")
	db, err := database.OpenMySQL(startupCtx, cfg)
	cancel()
	if err != nil {
		log.Fatalf("[DB] OpenMySQL failed: %v", err)
	}
	log.Println("[DB] MySQL connected")
	defer db.Close()

	log.Println("[SERVER] Creating handler...")
	handler := internalserver.NewHandler(db, cfg.FrontendOrigin)
	log.Println("[SERVER] Handler created")

	server := &http.Server{
		Addr:              cfg.HTTPAddress,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("[SERVER] Starting ListenAndServe on %s", server.Addr)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("[SERVER] ListenAndServe failed: %v", err)
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("[SERVER] graceful shutdown failed: %v", err)
		}
	}
}
