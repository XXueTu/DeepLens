//go:build eino

package agent

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/retriever"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

// ModelRegistry resolves an LLMConfig into a concrete Eino ChatModel.
type ModelRegistry interface {
	Get(cfg LLMConfig) (model.ChatModel, error)
}

// SkillCatalog resolves a list of tool names into Eino BaseTool instances.
type SkillCatalog interface {
	Resolve(names []string) (map[string]tool.BaseTool, error)
}

// GraphDependencies contains the pluggable components required to build an agent graph.
type GraphDependencies struct {
	ModelRegistry ModelRegistry
	SkillCatalog  SkillCatalog
	Retrievers    map[string]retriever.Retriever
}

// Runnable is the compiled Eino graph that can be invoked or streamed.
type Runnable interface {
	Invoke(ctx context.Context, input []*schema.Message, opts ...compose.Option) (*schema.Message, error)
	Stream(ctx context.Context, input []*schema.Message, opts ...compose.Option) (*schema.StreamReader[*schema.Message], error)
}

// BuildAgentGraph compiles a ReAct-style Eino Graph from an AgentSpec.
// The graph loops the model through tool nodes until the model returns a final answer.
func BuildAgentGraph(ctx context.Context, spec *AgentSpec, deps *GraphDependencies) (Runnable, error) {
	g := compose.NewGraph[[]*schema.Message, *schema.Message](
		compose.WithGenLocalState(func(ctx context.Context) *ConversationState {
			return &ConversationState{Messages: make([]*schema.Message, 0)}
		}),
	)

	// Node 1: prepend system prompt to incoming history.
	if err := g.AddLambdaNode("prepare", prepareMessagesNode(spec.SystemPrompt)); err != nil {
		return nil, fmt.Errorf("add prepare node: %w", err)
	}

	// Node 2: the LLM.
	chatModel, err := deps.ModelRegistry.Get(spec.LLM)
	if err != nil {
		return nil, fmt.Errorf("resolve model: %w", err)
	}
	if err := g.AddChatModelNode("model", chatModel); err != nil {
		return nil, fmt.Errorf("add model node: %w", err)
	}

	// Node 3: tools bound to this agent.
	tools, err := deps.SkillCatalog.Resolve(spec.Tools)
	if err != nil {
		return nil, fmt.Errorf("resolve tools: %w", err)
	}
	if len(tools) > 0 {
		if err := g.AddToolsNode("tools", tools); err != nil {
			return nil, fmt.Errorf("add tools node: %w", err)
		}
	}

	// Edges.
	_ = g.AddEdge(compose.START, "prepare")
	_ = g.AddEdge("prepare", "model")

	if len(tools) > 0 {
		branch := compose.NewStreamGraphBranch(func(ctx context.Context, msg *schema.Message) (string, bool) {
			if len(msg.ToolCalls) > 0 {
				return "tools", true
			}
			return compose.END, true
		}, map[string]string{"tools": "tools", compose.END: compose.END})

		if err := g.AddBranch("model", branch); err != nil {
			return nil, fmt.Errorf("add model branch: %w", err)
		}
		_ = g.AddEdge("tools", "model")
	} else {
		_ = g.AddEdge("model", compose.END)
	}

	runnable, err := g.Compile(ctx)
	if err != nil {
		return nil, fmt.Errorf("compile graph: %w", err)
	}
	return runnable, nil
}

func prepareMessagesNode(systemPrompt string) compose.Lambda {
	return compose.InvokableLambda(func(ctx context.Context, input []*schema.Message) ([]*schema.Message, error) {
		msgs := make([]*schema.Message, 0, len(input)+1)
		msgs = append(msgs, schema.SystemMessage(systemPrompt))
		msgs = append(msgs, input...)
		return msgs, nil
	})
}
