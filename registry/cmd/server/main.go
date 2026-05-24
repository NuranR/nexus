package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/NuranR/nexus/registry/internal/api"
	"github.com/NuranR/nexus/registry/internal/health"
)

func main() {
	// Connect to PostgreSQL
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		// Fallback for local development
		dbURL = "postgres://user:password@localhost:5432/nexus"
	}

	// Connect to the database with a retry loop
	var pool *pgxpool.Pool
	var err error

	maxRetries := 5
	for i := 0; i < maxRetries; i++ {
		pool, err = pgxpool.New(context.Background(), dbURL)
		if err == nil {
			// Ping the database to ensure it is accepting connections
			err = pool.Ping(context.Background())
			if err == nil {
				break
			}
		}

		fmt.Printf("Database not ready, retrying in 2 seconds... (%d/%d)\n", i+1, maxRetries)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatalf("Unable to connect to database after %d attempts: %v\n", maxRetries, err)
	}
	defer pool.Close()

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

	fmt.Println("⏱️  Starting background health monitor...")
	health.StartChecker(pool)

	// Start the Server
	port := "8080"
	fmt.Printf("🚀 Nexus Registry starting on port %s...\n", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Server failed: %v\n", err)
	}
}
