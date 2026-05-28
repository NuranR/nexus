package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/NuranR/nexus/registry/internal/domain"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgvector/pgvector-go"
)

type RegistryHandler struct {
	DB *pgxpool.Pool
}

type embedRequest struct {
	Prompt string `json:"prompt"`
}

type embedResponse struct {
	Embedding []float32 `json:"embedding"`
}

func (h *RegistryHandler) RegisterServer(w http.ResponseWriter, r *http.Request) {
	registryID := chi.URLParam(r, "registryId")

	// Decode the request body
	var req domain.RegisterServerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	// Ping the server to check its initial health status
	initialStatus := "unhealthy"
	client := &http.Client{Timeout: 3 * time.Second}
	respPing, errPing := client.Get(req.Endpoint)
	if errPing == nil && respPing.StatusCode == http.StatusOK {
		initialStatus = "healthy"
		respPing.Body.Close()
	}

	// Start a database transaction
	ctx := context.Background()
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback(ctx)

	// Insert the server
	var serverID string
	err = tx.QueryRow(ctx, `
			INSERT INTO mcp_servers (registry_id, name, description, endpoint, status)
			VALUES ((SELECT id FROM registries WHERE name = $1), $2, $3, $4, $5)
			ON CONFLICT (registry_id, name) DO UPDATE 
			SET endpoint = EXCLUDED.endpoint, status = $5, description = EXCLUDED.description
			RETURNING id
	`, registryID, req.Name, req.Description, req.Endpoint, initialStatus).Scan(&serverID)

	if err != nil {
		fmt.Printf("Error inserting server: %v\n", err)
		http.Error(w, "Failed to register server", http.StatusInternalServerError)
		return
	}

	// Clear old tools when a server restarts/re-registers
	_, err = tx.Exec(ctx, "DELETE FROM mcp_tools WHERE server_id = $1", serverID)
	if err != nil {
		http.Error(w, "Failed to update tools", http.StatusInternalServerError)
		return
	}

	// Insert the new Tools
	for _, tool := range req.Tools {
		embedText := fmt.Sprintf("%s: %s", tool.Name, tool.Description)

		embedding, err := fetchEmbedding(r.Context(), embedText)
		if err != nil {
			fmt.Printf("Error generating embedding for tool %s: %v\n", tool.Name, err)
			http.Error(w, "Failed to generate tool embedding", http.StatusInternalServerError)
			return
		}

		vec := pgvector.NewVector(embedding)

		_, err = tx.Exec(ctx, `
			INSERT INTO mcp_tools (server_id, name, description, input_schema, embedding)
			VALUES ($1, $2, $3, $4, $5) 
		`, serverID, tool.Name, tool.Description, tool.InputSchema, vec)

		if err != nil {
			fmt.Printf("Error inserting tool: %v\n", err)
			http.Error(w, "Failed to insert tool", http.StatusInternalServerError)
			return
		}
	}

	// Commit the transaction
	if err := tx.Commit(ctx); err != nil {
		http.Error(w, "Failed to save registration", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(fmt.Sprintf(`{"message": "Server %s registered successfully", "id": "%s"}`, req.Name, serverID)))
}

// pgvector cosine similarity search
func searchToolsInDB(ctx context.Context, db *pgxpool.Pool, registryName string, embedding []float32) ([]domain.ToolSearchResult, error) {
	query := `
		SELECT
			t.name,
			t.description,
			t.input_schema,
			s.name AS server_name,
			s.endpoint
		FROM mcp_tools t
		JOIN mcp_servers s ON t.server_id = s.id
		WHERE s.registry_id = (SELECT id FROM registries WHERE name = $1)
		  AND s.status = 'healthy'
		ORDER BY t.embedding <=> $2
		LIMIT 5;
	`

	vec := pgvector.NewVector(embedding)
	rows, err := db.Query(ctx, query, registryName, vec)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	// Initialize as an empty array to prevent JSON returning "null"
	results := make([]domain.ToolSearchResult, 0)

	for rows.Next() {
		var res domain.ToolSearchResult
		if err := rows.Scan(&res.Name, &res.Description, &res.InputSchema, &res.ServerName, &res.Endpoint); err != nil {
			return nil, fmt.Errorf("row scan failed: %w", err)
		}
		results = append(results, res)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration failed: %w", err)
	}

	return results, nil
}

func fetchEmbedding(ctx context.Context, text string) ([]float32, error) {
	reqBody, _ := json.Marshal(embedRequest{Prompt: text})

	embedderURL := os.Getenv("EMBEDDER_URL")
	if embedderURL == "" {
		embedderURL = "http://localhost:8000/api/embeddings"
	}

	req, err := http.NewRequestWithContext(ctx, "POST", embedderURL, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call embedder: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("embedder returned status %d: %s", resp.StatusCode, body)
	}

	var embRes embedResponse
	if err := json.NewDecoder(resp.Body).Decode(&embRes); err != nil {
		return nil, fmt.Errorf("failed to decode embedding: %w", err)
	}

	return embRes.Embedding, nil
}

// The endpoint the LangGraph agent hits
func (h *RegistryHandler) SearchTools(w http.ResponseWriter, r *http.Request) {
	registryID := chi.URLParam(r, "registryId")
	query := r.URL.Query().Get("q")

	if query == "" {
		http.Error(w, "Missing 'q' query parameter", http.StatusBadRequest)
		return
	}

	// Get the vector from Python
	embedding, err := fetchEmbedding(r.Context(), query)
	if err != nil {
		fmt.Printf("Embedding error: %v\n", err)
		http.Error(w, "Failed to generate embedding", http.StatusInternalServerError)
		return
	}

	// Search Postgres using pgvector
	tools, err := searchToolsInDB(r.Context(), h.DB, registryID, embedding)
	if err != nil {
		fmt.Printf("Database search error: %v\n", err)
		http.Error(w, "Failed to search tools", http.StatusInternalServerError)
		return
	}

	// Send back to LangGraph
	response := domain.SearchResponse{
		Tools: tools,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
