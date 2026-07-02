package mcp

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
)

// Manager loads MCP server configurations from the database and maintains runtime connections.
type Manager struct {
	db      *sql.DB
	runtime *Runtime
}

// NewManager creates a manager backed by the given database.
func NewManager(db *sql.DB) *Manager {
	return &Manager{db: db, runtime: NewRuntime()}
}

// Runtime returns the underlying runtime for tool discovery.
func (m *Manager) Runtime() *Runtime {
	return m.runtime
}

// LoadAll connects to all enabled MCP servers stored in the database.
func (m *Manager) LoadAll(ctx context.Context) error {
	rows, err := m.db.QueryContext(ctx,
		`SELECT id, name, transport, command, endpoint, env FROM mcp_servers`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		rec, err := scanServer(rows)
		if err != nil {
			log.Printf("scan mcp server: %v", err)
			continue
		}
		if err := m.runtime.AddServer(ctx, rec); err != nil {
			log.Printf("connect mcp server %s: %v", rec.Name, err)
		}
	}
	return rows.Err()
}

// Refresh disconnects and reconnects a single server by ID.
func (m *Manager) Refresh(ctx context.Context, id string) error {
	_ = m.runtime.RemoveServer(ctx, id)

	rec, err := m.loadServer(ctx, id)
	if err != nil {
		return err
	}
	return m.runtime.AddServer(ctx, rec)
}

// OnCreated should be called after a new MCP server row is inserted.
func (m *Manager) OnCreated(ctx context.Context, id string) error {
	return m.Refresh(ctx, id)
}

// OnDeleted should be called after an MCP server row is removed.
func (m *Manager) OnDeleted(ctx context.Context, id string) error {
	return m.runtime.RemoveServer(ctx, id)
}

func (m *Manager) loadServer(ctx context.Context, id string) (*ServerRecord, error) {
	row := m.db.QueryRowContext(ctx,
		`SELECT id, name, transport, command, endpoint, env FROM mcp_servers WHERE id = $1`, id)
	return scanServer(row)
}

func scanServer(scanner interface {
	Scan(dest ...any) error
}) (*ServerRecord, error) {
	rec := &ServerRecord{Env: make(map[string]string)}
	var envJSON []byte
	if err := scanner.Scan(&rec.ID, &rec.Name, &rec.Transport,
		&rec.Command, &rec.Endpoint, &envJSON); err != nil {
		return nil, err
	}
	if len(envJSON) > 0 {
		_ = json.Unmarshal(envJSON, &rec.Env)
	}
	return rec, nil
}

// _ avoids unused import lint for fmt.
var _ = fmt.Sprintf
