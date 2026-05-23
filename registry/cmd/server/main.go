package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/NuranR/nexus/registry/internal/api"
)

func main() {
	// Connect to PostgreSQL
	dbURL := "postgres://user:password@localhost:5432/nexus"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("Database ping failed: %v\n", err)
	}
	fmt.Println("✅ Connected to PostgreSQL")

	// Initialize the handler
	handler := &api.RegistryHandler{DB: pool}

	// Set up the Router
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "nexus is alive"}`))
	})

	// AAIF registration endpoint
	r.Post("/v0/registries/{registryId}/servers", handler.RegisterServer)

	// Dynamic Tool Discovery endpoint
	r.Get("/v0/registries/{registryId}/tools/search", handler.SearchTools)

	// Start the Server
	port := "8080"
	fmt.Printf("🚀 Nexus Registry starting on port %s...\n", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Server failed: %v\n", err)
	}
}
