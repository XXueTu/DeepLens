package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// MockExecutor is a non-Eino implementation of Executor used for development
// and when the Eino module cannot be downloaded. It simulates thinking,
// optional tool calls, and a final response.
type MockExecutor struct {
	// Tools defines the set of tools the mock can "invoke" by name.
	Tools map[string]func(input json.RawMessage) (any, error)
}

// NewMockExecutor creates a default mock executor with a few built-in fake tools.
func NewMockExecutor() *MockExecutor {
	return &MockExecutor{
		Tools: map[string]func(input json.RawMessage) (any, error){
			"calculator": func(input json.RawMessage) (any, error) {
				return map[string]string{"result": "42", "note": "mock calculation"}, nil
			},
			"web_search": func(input json.RawMessage) (any, error) {
				return map[string]string{"summary": "Mock search results for your query."}, nil
			},
		},
	}
}

// Execute simulates an agent turn by emitting thinking, tool calls, and final events.
func (e *MockExecutor) Execute(ctx context.Context, spec *AgentSpec, history []Message, userMessage string, out chan<- AgentEvent) error {
	emit(out, AgentEvent{Type: EventTypeThinking, Content: "Analyzing the request..."})
	time.Sleep(300 * time.Millisecond)

	// Simulate a tool call if the agent config lists known tools.
	for _, name := range spec.Tools {
		if fn, ok := e.Tools[name]; ok {
			emit(out, AgentEvent{
				Type: EventTypeThinking,
				Content: fmt.Sprintf("Decided to call tool %q", name),
			})
			time.Sleep(200 * time.Millisecond)

			toolInput := map[string]string{"query": userMessage}
			inputBytes, _ := json.Marshal(toolInput)
			emit(out, AgentEvent{
				Type: EventTypeToolCall,
				ToolCall: &ToolCallEvent{
					ID:    "call_" + name,
					Name:  name,
					Input: inputBytes,
				},
			})
			time.Sleep(400 * time.Millisecond)

			output, err := fn(inputBytes)
			if err != nil {
				return err
			}
			outputBytes, _ := json.Marshal(output)
			emit(out, AgentEvent{
				Type: EventTypeToolResult,
				ToolResult: &ToolResultEvent{
					ID:         "call_" + name,
					Output:     outputBytes,
					DurationMs: 150,
				},
			})
			time.Sleep(200 * time.Millisecond)
		}
	}

	emit(out, AgentEvent{Type: EventTypeThinking, Content: "Formulating final answer..."})
	time.Sleep(300 * time.Millisecond)

	reply := fmt.Sprintf("This is a mock response from agent %q. You said: %s", spec.Name, strings.TrimSpace(userMessage))
	emit(out, AgentEvent{Type: EventTypeFinal, Content: reply})
	return nil
}
