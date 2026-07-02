package agent

import (
	"context"
	"encoding/json"
)

// Message represents a single turn in a conversation.
// It mirrors the subset of github.com/cloudwego/eino/schema.Message used by this project.
type Message struct {
	Role      string     `json:"role"`
	Content   string     `json:"content"`
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
}

// ToolCall describes a tool invocation requested by the model.
type ToolCall struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

// ToolResult describes the outcome of a tool invocation.
type ToolResult struct {
	ID         string          `json:"id"`
	Output     json.RawMessage `json:"output"`
	DurationMs int64           `json:"duration_ms"`
}

// Session represents a persisted conversation including full message history.
type Session struct {
	ID       string    `json:"id"`
	AgentID  string    `json:"agent_id"`
	UserID   string    `json:"user_id,omitempty"`
	Title    string    `json:"title,omitempty"`
	Messages []Message `json:"messages"`
}

// RunRequest triggers a single agent turn.
type RunRequest struct {
	SessionID string `json:"session_id"`
	AgentID   string `json:"agent_id"`
	Message   string `json:"message"`
}

// Executor abstracts the actual agent execution backend (Eino graph or mock).
type Executor interface {
	Execute(ctx context.Context, spec *AgentSpec, history []Message, userMessage string, out chan<- AgentEvent) error
}
