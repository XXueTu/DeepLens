//go:build eino

package mcp

import (
	"context"
	"encoding/json"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// ToEinoTools converts local MCP-backed Tools into Eino schema.Tool instances.
func ToEinoTools(tools []Tool) ([]tool.BaseTool, error) {
	var out []tool.BaseTool
	for _, t := range tools {
		info := &schema.ToolInfo{
			Name:        t.Name(),
			Desc:        t.Description(),
			ParamsOneOf: schema.NewParamsOneOfByOpenAPIV3(t.Schema()),
		}
		bt, err := tool.NewTool(info, func(ctx context.Context, input *schema.ToolCallRequest) (string, error) {
			result, err := t.Invoke(ctx, input.Arguments)
			if err != nil {
				return "", err
			}
			bytes, _ := json.Marshal(result)
			return string(bytes), nil
		})
		if err != nil {
			return nil, err
		}
		out = append(out, bt)
	}
	return out, nil
}
