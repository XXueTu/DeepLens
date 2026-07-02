package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"
)

// ServerRecord holds runtime information for a single MCP server connection.
type ServerRecord struct {
	ID        string
	Name      string
	Transport string
	Command   string
	Endpoint  string
	Env       map[string]string
	client    *Client
	tools     []Tool
	mu        sync.RWMutex
	lastErr   error
}

// Runtime manages the lifecycle of MCP server connections.
type Runtime struct {
	servers map[string]*ServerRecord
	mu      sync.RWMutex
}

// NewRuntime creates an empty MCP runtime manager.
func NewRuntime() *Runtime {
	return &Runtime{servers: make(map[string]*ServerRecord)}
}

// AddServer registers and connects to an MCP server.
func (r *Runtime) AddServer(ctx context.Context, rec *ServerRecord) error {
	var c *Client
	var err error

	switch rec.Transport {
	case "stdio":
		env := make([]string, 0, len(rec.Env))
		for k, v := range rec.Env {
			env = append(env, fmt.Sprintf("%s=%s", k, v))
		}
		parts := splitCommand(rec.Command)
		if len(parts) == 0 {
			return fmt.Errorf("empty command")
		}
		c, err = NewStdioClient(rec.Name, parts[0], env, parts[1:])
	case "sse":
		c, err = NewSSEClient(rec.Name, rec.Endpoint)
	default:
		return fmt.Errorf("unsupported transport: %s", rec.Transport)
	}
	if err != nil {
		rec.lastErr = err
		return err
	}

	if err := c.Initialize(ctx); err != nil {
		_ = c.Close(ctx)
		rec.lastErr = err
		return fmt.Errorf("initialize: %w", err)
	}

	mcpTools, err := c.ListTools(ctx)
	if err != nil {
		log.Printf("mcp server %s list tools: %v", rec.Name, err)
	}

	rec.client = c
	rec.tools = make([]Tool, 0, len(mcpTools))
	for _, t := range mcpTools {
		rec.tools = append(rec.tools, newMCPTool(rec.Name, t, c))
	}

	r.mu.Lock()
	r.servers[rec.ID] = rec
	r.mu.Unlock()

	log.Printf("mcp server %s connected with %d tools", rec.Name, len(rec.tools))
	return nil
}

// RemoveServer disconnects and removes an MCP server.
func (r *Runtime) RemoveServer(ctx context.Context, id string) error {
	r.mu.Lock()
	rec, ok := r.servers[id]
	delete(r.servers, id)
	r.mu.Unlock()

	if !ok {
		return fmt.Errorf("server not found")
	}
	if rec.client != nil {
		return rec.client.Close(ctx)
	}
	return nil
}

// ListTools returns all tools from all connected MCP servers.
func (r *Runtime) ListTools() []Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var all []Tool
	for _, rec := range r.servers {
		rec.mu.RLock()
		all = append(all, rec.tools...)
		rec.mu.RUnlock()
	}
	return all
}

// HealthCheck pings every connected server and reconnects on failure.
func (r *Runtime) HealthCheck(ctx context.Context) {
	r.mu.RLock()
	servers := make([]*ServerRecord, 0, len(r.servers))
	for _, rec := range r.servers {
		servers = append(servers, rec)
	}
	r.mu.RUnlock()

	for _, rec := range servers {
		if rec.client == nil {
			continue
		}
		if err := rec.client.Ping(ctx); err != nil {
			log.Printf("mcp server %s health check failed: %v", rec.Name, err)
			_ = r.RemoveServer(ctx, rec.ID)
			_ = r.AddServer(ctx, rec)
		}
	}
}

// StartHealthChecks begins periodic health checks.
func (r *Runtime) StartHealthChecks(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.HealthCheck(ctx)
		}
	}
}

func splitCommand(cmd string) []string {
	// Naive split; production should use a proper shell parser if needed.
	return fields(cmd)
}

func fields(s string) []string {
	// Very basic whitespace split.
	var out []string
	var cur string
	for _, r := range s {
		if r == ' ' || r == '\t' {
			if cur != "" {
				out = append(out, cur)
				cur = ""
			}
		} else {
			cur += string(r)
		}
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

// _ avoids unused import lint for json in this file.
var _ = json.Marshal
