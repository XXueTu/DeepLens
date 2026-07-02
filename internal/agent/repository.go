package agent

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

// AgentRepository provides database-backed CRUD for agent configurations.
type AgentRepository struct {
	db *sql.DB
}

// NewAgentRepository creates an agent repository.
func NewAgentRepository(db *sql.DB) *AgentRepository {
	return &AgentRepository{db: db}
}

// Create inserts a new agent from a parsed AgentSpec.
func (r *AgentRepository) Create(ctx context.Context, spec *AgentSpec) (*AgentSpec, error) {
	id := uuid.New().String()
	llmJSON, _ := json.Marshal(spec.LLM)
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO agents (id, name, description, system_prompt, llm_config, tool_names, dataset_ids)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		id, spec.Name, spec.Description, spec.SystemPrompt, llmJSON, spec.Tools, spec.Datasets)
	if err != nil {
		return nil, fmt.Errorf("create agent: %w", err)
	}
	return r.Get(ctx, id)
}

// Get retrieves an agent by ID.
func (r *AgentRepository) Get(ctx context.Context, id string) (*AgentSpec, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT name, description, system_prompt, llm_config, tool_names, dataset_ids
		 FROM agents WHERE id = $1`, id)

	spec := &AgentSpec{}
	var llmJSON []byte
	if err := row.Scan(
		&spec.Name, &spec.Description, &spec.SystemPrompt,
		&llmJSON, &spec.Tools, &spec.Datasets); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("agent not found")
		}
		return nil, fmt.Errorf("get agent: %w", err)
	}
	if err := json.Unmarshal(llmJSON, &spec.LLM); err != nil {
		return nil, fmt.Errorf("parse llm config: %w", err)
	}
	return spec, nil
}

// List returns all active agents.
func (r *AgentRepository) List(ctx context.Context) ([]AgentSpec, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT name, description, system_prompt, llm_config, tool_names, dataset_ids
		 FROM agents WHERE status = 'active' ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list agents: %w", err)
	}
	defer rows.Close()

	var agents []AgentSpec
	for rows.Next() {
		var spec AgentSpec
		var llmJSON []byte
		if err := rows.Scan(
			&spec.Name, &spec.Description, &spec.SystemPrompt,
			&llmJSON, &spec.Tools, &spec.Datasets); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(llmJSON, &spec.LLM)
		agents = append(agents, spec)
	}
	return agents, rows.Err()
}

// Update modifies an existing agent.
func (r *AgentRepository) Update(ctx context.Context, id string, spec *AgentSpec) (*AgentSpec, error) {
	llmJSON, _ := json.Marshal(spec.LLM)
	_, err := r.db.ExecContext(ctx,
		`UPDATE agents SET name=$1, description=$2, system_prompt=$3, llm_config=$4, tool_names=$5, dataset_ids=$6, updated_at=NOW()
		 WHERE id=$7`,
		spec.Name, spec.Description, spec.SystemPrompt, llmJSON, spec.Tools, spec.Datasets, id)
	if err != nil {
		return nil, fmt.Errorf("update agent: %w", err)
	}
	return r.Get(ctx, id)
}

// Delete soft-deletes an agent by setting status to 'archived'.
func (r *AgentRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE agents SET status='archived', updated_at=NOW() WHERE id=$1`, id)
	return err
}
