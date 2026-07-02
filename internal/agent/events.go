package agent

import "encoding/json"

// AgentEventType enumerates the stream events emitted by AgentRuntime.Run.
type AgentEventType string

const (
	EventTypeThinking   AgentEventType = "thinking"
	EventTypeToolCall   AgentEventType = "tool_call"
	EventTypeToolResult AgentEventType = "tool_result"
	EventTypeFinal      AgentEventType = "final"
	EventTypeError      AgentEventType = "error"
)

// AgentEvent is a single SSE payload sent to clients during agent execution.
type AgentEvent struct {
	Type       AgentEventType   `json:"type"`
	Content    string           `json:"content,omitempty"`
	ToolCall   *ToolCallEvent   `json:"tool_call,omitempty"`
	ToolResult *ToolResultEvent `json:"tool_result,omitempty"`
	Error      string           `json:"error,omitempty"`
}

// ToolCallEvent is emitted when the LLM decides to invoke a tool.
type ToolCallEvent struct {
	ID    string          `json:"id"`
	Name  string          `json:"name"`
	Input json.RawMessage `json:"input"`
}

// ToolResultEvent is emitted after a tool finishes executing.
type ToolResultEvent struct {
	ID         string          `json:"id"`
	Output     json.RawMessage `json:"output"`
	DurationMs int64           `json:"duration_ms"`
}
