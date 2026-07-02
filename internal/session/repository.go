package session

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"DeepLens/internal/agent"

	"github.com/google/uuid"
)

// Repository provides database-backed implementations for session operations.
type Repository struct {
	db *sql.DB
}

// NewRepository creates a session repository.
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// Create inserts a new session and returns it.
func (r *Repository) Create(ctx context.Context, agentID, userID, title string) (*agent.Session, error) {
	id := uuid.New().String()
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO sessions (id, agent_id, user_id, title) VALUES ($1, $2, $3, $4)`,
		id, agentID, userID, title)
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}
	return r.Load(ctx, id)
}

// Load retrieves a session with its full message history.
func (r *Repository) Load(ctx context.Context, sessionID string) (*agent.Session, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, agent_id, user_id, title FROM sessions WHERE id = $1`, sessionID)

	s := &agent.Session{Messages: []agent.Message{}}
	var userID, title sql.NullString
	if err := row.Scan(&s.ID, &s.AgentID, &userID, &title); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("session not found")
		}
		return nil, fmt.Errorf("load session: %w", err)
	}
	s.UserID = userID.String
	s.Title = title.String

	messages, err := r.loadMessages(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	s.Messages = messages
	return s, nil
}

// List returns sessions for a user, ordered by most recent update.
func (r *Repository) List(ctx context.Context, userID string, limit, offset int) ([]agent.Session, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, agent_id, user_id, title, created_at, updated_at FROM sessions
		 WHERE user_id = $1 ORDER BY updated_at DESC LIMIT $2 OFFSET $3`,
		userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	defer rows.Close()

	var sessions []agent.Session
	for rows.Next() {
		var s agent.Session
		var uid, title sql.NullString
		var createdAt, updatedAt sql.NullTime
		if err := rows.Scan(&s.ID, &s.AgentID, &uid, &title, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		s.UserID = uid.String
		s.Title = title.String
		sessions = append(sessions, s)
	}
	return sessions, rows.Err()
}

// Delete removes a session and its messages/tool calls.
func (r *Repository) Delete(ctx context.Context, sessionID string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM sessions WHERE id = $1`, sessionID)
	return err
}

// AppendMessage adds a message to a session.
func (r *Repository) AppendMessage(ctx context.Context, sessionID string, msg agent.Message) error {
	toolCallsJSON, _ := json.Marshal(msg.ToolCalls)
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO messages (session_id, role, content, tool_calls) VALUES ($1, $2, $3, $4)`,
		sessionID, msg.Role, msg.Content, toolCallsJSON)
	if err != nil {
		return fmt.Errorf("append message: %w", err)
	}
	_, _ = r.db.ExecContext(ctx, `UPDATE sessions SET updated_at = NOW() WHERE id = $1`, sessionID)
	return nil
}

// AppendToolCall records a tool invocation result.
func (r *Repository) AppendToolCall(ctx context.Context, sessionID string, tc *agent.ToolCallEvent, result *agent.ToolResultEvent) error {
	args, _ := json.Marshal(tc.Input)
	output, _ := json.Marshal(result.Output)
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO tool_calls (session_id, name, arguments, output, status, finished_at)
		 VALUES ($1, $2, $3, $4, $5, NOW())`,
		sessionID, tc.Name, args, output, "completed")
	return err
}

// GetAgentSpec loads an agent spec from the agents table.
// In production this may join with agent.md storage; here we reconstruct from DB columns.
func (r *Repository) GetAgentSpec(ctx context.Context, agentID string) (*agent.AgentSpec, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT name, description, system_prompt, llm_config, tool_names, dataset_ids
		 FROM agents WHERE id = $1`, agentID)

	var spec agent.AgentSpec
	var llmConfigJSON []byte
	if err := row.Scan(
		&spec.Name, &spec.Description, &spec.SystemPrompt,
		&llmConfigJSON, &spec.Tools, &spec.Datasets); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("agent not found")
		}
		return nil, fmt.Errorf("load agent spec: %w", err)
	}
	if err := json.Unmarshal(llmConfigJSON, &spec.LLM); err != nil {
		return nil, fmt.Errorf("parse llm config: %w", err)
	}
	return &spec, nil
}

func (r *Repository) loadMessages(ctx context.Context, sessionID string) ([]agent.Message, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT role, content, tool_calls FROM messages WHERE session_id = $1 ORDER BY created_at ASC`,
		sessionID)
	if err != nil {
		return nil, fmt.Errorf("load messages: %w", err)
	}
	defer rows.Close()

	var messages []agent.Message
	for rows.Next() {
		var msg agent.Message
		var toolCallsJSON []byte
		if err := rows.Scan(&msg.Role, &msg.Content, &toolCallsJSON); err != nil {
			return nil, err
		}
		if len(toolCallsJSON) > 0 {
			_ = json.Unmarshal(toolCallsJSON, &msg.ToolCalls)
		}
		messages = append(messages, msg)
	}
	return messages, rows.Err()
}
