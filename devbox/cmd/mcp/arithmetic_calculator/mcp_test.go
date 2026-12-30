package arithmetic_calculator

import (
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestArithCalculatorServer_ToolCalls(t *testing.T) {
	ctx := context.Background()
	server, err := createArithCalcServer()
	if err != nil {
		t.Fatal(err)
	}
	st, ct := mcp.NewInMemoryTransports()
	ss, err := server.Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	tools, err := cs.ListTools(ctx, nil)
	if err != nil || len(tools.Tools) != 3 {
		t.Fatalf("tools: %#v, %v", tools, err)
	}
	result, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "calculate", Arguments: map[string]any{"operation": "add", "x": 1, "y": 2}})
	if err != nil {
		t.Fatal(err)
	}
	if content, ok := result.Content[0].(*mcp.TextContent); !ok || content.Text != "3.00" {
		t.Fatalf("result: %#v", result)
	}
	result, err = cs.CallTool(ctx, &mcp.CallToolParams{Name: "calculate", Arguments: map[string]any{"operation": "add", "x": 1}})
	if err == nil && (result == nil || !result.IsError) {
		t.Fatalf("expected invalid arguments: %#v", result)
	}
	prompts, err := cs.ListPrompts(ctx, nil)
	if err != nil || len(prompts.Prompts) != 1 {
		t.Fatalf("prompts: %#v, %v", prompts, err)
	}
}
