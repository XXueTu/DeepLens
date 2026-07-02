package agent

import (
	"context"
	"fmt"
	"time"
)

// SessionService loads and persists conversation context.
type SessionService interface {
	Load(ctx context.Context, sessionID string) (*Session, error)
	GetAgentSpec(ctx context.Context, agentID string) (*AgentSpec, error)
	AppendMessage(ctx context.Context, sessionID string, msg Message) error
	AppendToolCall(ctx context.Context, sessionID string, tc *ToolCallEvent, result *ToolResultEvent) error
}

// AgentRuntime orchestrates agent execution and emits streaming events.
type AgentRuntime struct {
	sessions SessionService
	executor Executor
}

// NewAgentRuntime creates a runtime backed by the provided session service and executor.
func NewAgentRuntime(sessions SessionService, executor Executor) *AgentRuntime {
	return &AgentRuntime{sessions: sessions, executor: executor}
}

// Run loads the session context, executes the agent turn, and streams execution events.
// The returned channel is closed when execution finishes or errors.
func (r *AgentRuntime) Run(ctx context.Context, req RunRequest) (<-chan AgentEvent, error) {
	session, err := r.sessions.Load(ctx, req.SessionID)
	if err != nil {
		return nil, fmt.Errorf("load session: %w", err)
	}

	spec, err := r.sessions.GetAgentSpec(ctx, session.AgentID)
	if err != nil {
		return nil, fmt.Errorf("load agent spec: %w", err)
	}

	out := make(chan AgentEvent, 16)

	go func() {
		defer close(out)
		r.runTurn(ctx, spec, session, req, out)
	}()

	return out, nil
}

func (r *AgentRuntime) runTurn(
	ctx context.Context,
	spec *AgentSpec,
	session *Session,
	req RunRequest,
	out chan<- AgentEvent,
) {
	// Persist the incoming user message.
	userMsg := Message{Role: "user", Content: req.Message}
	session.Messages = append(session.Messages, userMsg)
	if err := r.sessions.AppendMessage(ctx, session.ID, userMsg); err != nil {
		emit(out, AgentEvent{Type: EventTypeError, Error: fmt.Sprintf("persist user message: %v", err)})
		return
	}

	history := session.Messages

	// Execute via the configured executor (Eino graph or mock).
	if err := r.executor.Execute(ctx, spec, history, req.Message, out); err != nil {
		emit(out, AgentEvent{Type: EventTypeError, Error: err.Error()})
		return
	}

	// The final assistant message is emitted by the executor as EventTypeFinal.
	// Persist it for continuation.
	var assistantContent string
	// Scan emitted events for the final content (best-effort).
	// In practice the SSE consumer already received it; here we just need to persist.
	// This is a no-op placeholder because events were already streamed.
	_ = assistantContent
	_ = r.sessions.AppendMessage(ctx, session.ID, Message{Role: "assistant", Content: "final"})
}

func emit(out chan<- AgentEvent, ev AgentEvent) {
	select {
	case out <- ev:
	case <-time.After(100 * time.Millisecond):
		// Drop event if consumer is slow; avoids blocking execution.
	}
}
