package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/NuranR/nexus/registry/internal/domain"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgvector/pgvector-go"
)

type RegistryHandler struct {
	DB *pgxpool.Pool
}

func (h *RegistryHandler) RegisterServer(w http.ResponseWriter, r *http.Request) {
	registryID := chi.URLParam(r, "registryID")

	// Decode the request body
	var req domain.RegisterServerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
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
			VALUES ((SELECT id FROM registries WHERE name = $1), $2, $3, $4, 'healthy')
			ON CONFLICT (registry_id, name) DO UPDATE 
			SET endpoint = EXCLUDED.endpoint, status = 'healthy', description = EXCLUDED.description
			RETURNING id
	`, registryID, req.Name, req.Description, req.Endpoint).Scan(&serverID)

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
		_, err = tx.Exec(ctx, `
			INSERT INTO mcp_tools (server_id, name, description, input_schema, embedding)
			VALUES ($1, $2, $3, $4, NULL) 
		`, serverID, tool.Name, tool.Description, tool.InputSchema)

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

	// Convert Go float arrays to Postgres vectors
	vec := pgvector.NewVector(embedding)

	rows, err := db.Query(ctx, query, registryName, vec)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	var results []domain.ToolSearchResult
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
