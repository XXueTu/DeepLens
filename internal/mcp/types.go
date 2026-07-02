package mcp

import (
	"context"
	"encoding/json"
)

// Tool is the local abstraction for any invocable tool, whether built-in, from MCP, or from Eino.
type Tool interface {
	Name() string
	Description() string
	Schema() json.RawMessage
	Invoke(ctx context.Context, input json.RawMessage) (any, error)
}

// _ avoids unused import lint for json in this skeleton if no other code uses it.
var _ = json.Marshal
