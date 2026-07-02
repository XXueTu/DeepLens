package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
)

// mcpTool adapts an MCP tool to the local Tool interface.
type mcpTool struct {
	server  string
	tool    mcp.Tool
	client  *Client
}

func newMCPTool(server string, tool mcp.Tool, client *Client) Tool {
	return &mcpTool{server: server, tool: tool, client: client}
}

func (t *mcpTool) Name() string {
	return fmt.Sprintf("%s/%s", t.server, t.tool.Name)
}

func (t *mcpTool) Description() string {
	return t.tool.Description
}

func (t *mcpTool) Schema() json.RawMessage {
	if t.tool.RawInputSchema != nil {
		return t.tool.RawInputSchema
	}
	schema, _ := json.Marshal(t.tool.InputSchema)
	return schema
}

func (t *mcpTool) Invoke(ctx context.Context, input json.RawMessage) (any, error) {
	result, err := t.client.CallTool(ctx, t.tool.Name, input)
	if err != nil {
		return nil, err
	}
	if result.IsError {
		return result.Content, fmt.Errorf("tool execution error")
	}
	return result.Content, nil
}
