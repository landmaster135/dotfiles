package context7

import (
	"context"
	"testing"

	mcpTest "github.com/landmaster135/devbox/internal/mcp_infra_official/infrastructures/testutil"
	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
)

func TestContext7Server_ToolRegistration(t *testing.T) {
	ctx := context.Background()
	s, err := createContext7Server()
	if err != nil {
		t.Fatal(err)
	}
	cs := mcpTest.Connect(t, ctx, s)
	tools, err := cs.ListTools(ctx, nil)
	if err != nil || len(tools.Tools) != 2 {
		t.Fatalf("tools: %#v, %v", tools, err)
	}
	result, err := cs.CallTool(ctx, &mcpInfraUsecases.CallToolParams{Name: "get_library_docs", Arguments: map[string]any{"library_id": "invalid"}})
	if err != nil || result == nil || !result.IsError {
		t.Fatalf("invalid library: %#v, %v", result, err)
	}
}
