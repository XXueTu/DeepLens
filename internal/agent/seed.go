package agent

import (
	"context"
	"database/sql"
	"fmt"
	"os"
)

// SeedDefaultAgent reads agents/default.agent.md and inserts it if the agents table is empty.
func SeedDefaultAgent(db *sql.DB) error {
	repo := NewAgentRepository(db)

	var count int
	if err := db.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM agents WHERE status='active'").Scan(&count); err != nil {
		return fmt.Errorf("count agents: %w", err)
	}
	if count > 0 {
		return nil
	}

	raw, err := os.ReadFile("agents/default.agent.md")
	if err != nil {
		return fmt.Errorf("read default.agent.md: %w", err)
	}

	spec, err := ParseAgentMD(raw)
	if err != nil {
		return fmt.Errorf("parse default.agent.md: %w", err)
	}

	_, err = repo.Create(context.Background(), spec)
	if err != nil {
		return fmt.Errorf("seed default agent: %w", err)
	}
	return nil
}
