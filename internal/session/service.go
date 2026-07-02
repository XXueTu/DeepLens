// Package session defines the domain service interface for conversation management.
// The concrete implementation lives in internal/session/service_impl.go (or repository + service).
package session

import (
	"context"

	"DeepLens/internal/agent"
)

// Service provides CRUD and continuation support for conversations.
type Service interface {
	Load(ctx context.Context, sessionID string) (*agent.Session, error)
	GetAgentSpec(ctx context.Context, agentID string) (*agent.AgentSpec, error)
	AppendMessage(ctx context.Context, sessionID string, msg agent.Message) error
	AppendToolCall(ctx context.Context, sessionID string, tc *agent.ToolCallEvent, result *agent.ToolResultEvent) error
}
