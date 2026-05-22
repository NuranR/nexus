package domain

import "encoding/json"

// Payload coming from an MCP Server when it starts
type RegisterServerRequest struct {
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Endpoint    string        `json:"endpoint"`
	Tools       []ToolRequest `json:"tools"`
}

// An individual tool exposed by the server
type ToolRequest struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"input_schema"`
}
