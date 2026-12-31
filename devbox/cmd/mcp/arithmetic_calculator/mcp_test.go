package arithmetic_calculator

import (
	"context"
	"testing"

	mcpTest "github.com/landmaster135/devbox/internal/mcp_infra_official/infrastructures/testutil"
	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
)

func TestArithCalculatorServer_ToolCalls(t *testing.T) {
	ctx := context.Background()
	server, err := createArithCalcServer()
	if err != nil {
		t.Fatal(err)
	}
	cs := mcpTest.Connect(t, ctx, server)
	tools, err := cs.ListTools(ctx, nil)
	if err != nil || len(tools.Tools) != 3 {
		t.Fatalf("tools: %#v, %v", tools, err)
	}
	result, err := cs.CallTool(ctx, &mcpInfraUsecases.CallToolParams{Name: "calculate", Arguments: map[string]any{"operation": "add", "x": 1, "y": 2}})
	if err != nil {
		t.Fatal(err)
	}
	if content, ok := result.Content[0].(*mcpInfraUsecases.TextContent); !ok || content.Text != "3.00" {
		t.Fatalf("result: %#v", result)
	}
	result, err = cs.CallTool(ctx, &mcpInfraUsecases.CallToolParams{Name: "calculate", Arguments: map[string]any{"operation": "add", "x": 1}})
	if err == nil && (result == nil || !result.IsError) {
		t.Fatalf("expected invalid arguments: %#v", result)
	}
	prompts, err := cs.ListPrompts(ctx, nil)
	if err != nil || len(prompts.Prompts) != 1 {
		t.Fatalf("prompts: %#v, %v", prompts, err)
	}
}
