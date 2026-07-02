package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
)

// Client wraps an MCP client connection and provides high-level operations.
type Client struct {
	name   string
	client client.MCPClient
}

// NewStdioClient launches an MCP server subprocess and connects over stdio.
func NewStdioClient(name, command string, env []string, args []string) (*Client, error) {
	c, err := client.NewStdioMCPClient(command, env, args...)
	if err != nil {
		return nil, fmt.Errorf("stdio mcp client: %w", err)
	}
	return &Client{name: name, client: c}, nil
}

// NewSSEClient connects to an MCP server over Server-Sent Events.
func NewSSEClient(name, baseURL string) (*Client, error) {
	c, err := client.NewSSEMCPClient(baseURL)
	if err != nil {
		return nil, fmt.Errorf("sse mcp client: %w", err)
	}
	return &Client{name: name, client: c}, nil
}

// Initialize performs the MCP handshake.
func (c *Client) Initialize(ctx context.Context) error {
	_, err := c.client.Initialize(ctx, mcp.InitializeRequest{
		Request: mcp.Request{},
		Params: mcp.InitializeParams{
			ProtocolVersion: mcp.LATEST_PROTOCOL_VERSION,
			Capabilities:    mcp.ClientCapabilities{},
			ClientInfo: mcp.Implementation{
				Name:    "DeepLens",
				Version: "0.1.0",
			},
		},
	})
	return err
}

// ListTools discovers tools exposed by the MCP server.
func (c *Client) ListTools(ctx context.Context) ([]mcp.Tool, error) {
	result, err := c.client.ListTools(ctx, mcp.ListToolsRequest{})
	if err != nil {
		return nil, err
	}
	return result.Tools, nil
}

// CallTool invokes a tool by name with the given JSON arguments.
func (c *Client) CallTool(ctx context.Context, name string, arguments json.RawMessage) (*mcp.CallToolResult, error) {
	var args any
	if len(arguments) > 0 {
		_ = json.Unmarshal(arguments, &args)
	}
	return c.client.CallTool(ctx, mcp.CallToolRequest{
		Request: mcp.Request{},
		Params: mcp.CallToolParams{
			Name:      name,
			Arguments: args,
		},
	})
}

// Ping checks server liveness.
func (c *Client) Ping(ctx context.Context) error {
	return c.client.Ping(ctx)
}

// Close terminates the client connection.
func (c *Client) Close(ctx context.Context) error {
	if closer, ok := c.client.(interface{ Close() error }); ok {
		return closer.Close()
	}
	return nil
}

// Name returns the configured server name.
func (c *Client) Name() string { return c.name }
