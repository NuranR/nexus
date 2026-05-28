package health

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Runs a continuous background goroutine to monitor MCP servers
func StartChecker(db *pgxpool.Pool) {
	ticker := time.NewTicker(30 * time.Second)
	client := &http.Client{Timeout: 5 * time.Second}

	go func() {
		for range ticker.C {
			pingServers(db, client)
		}
	}()
}

func pingServers(db *pgxpool.Pool, client *http.Client) {
	ctx := context.Background()

	// Grab all registered servers
	rows, err := db.Query(ctx, "SELECT id, endpoint FROM mcp_servers")
	if err != nil {
		log.Printf("Health check failed to query servers: %v", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var id, endpoint string
		if err := rows.Scan(&id, &endpoint); err != nil {
			continue
		}

		// Ping the server concurrently
		go func(serverID, url string) {
			status := "unhealthy"
			resp, err := client.Get(url)
			if err == nil && resp.StatusCode == http.StatusOK {
				status = "healthy"
				resp.Body.Close()
			}

			// Update the database with the new status
			_, err = db.Exec(ctx, "UPDATE mcp_servers SET status = $1 WHERE id = $2", status, serverID)
			if err != nil {
				log.Printf("Failed to update status for server %s: %v", serverID, err)
			}
		}(id, endpoint)
	}
}
