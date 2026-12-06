package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"hackathon/backend/internal/ai"
	"hackathon/backend/internal/api"
)

func main() {
	generator := ai.NewVertexGenerator()
	server := api.NewServer(generator)

	httpServer := &http.Server{
		Addr:              listenAddress(),
		Handler:           server.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("API listening on %s", httpServer.Addr)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func listenAddress() string {
	if address := os.Getenv("HTTP_ADDR"); address != "" {
		return address
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return ":" + port
}
