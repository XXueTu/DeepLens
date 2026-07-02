//go:build eino

package agent

import "github.com/cloudwego/eino/schema"

// ConversationState holds the running message history inside an Eino Graph.
// It is generated per invocation via compose.WithGenLocalState.
type ConversationState struct {
	Messages []*schema.Message
}
