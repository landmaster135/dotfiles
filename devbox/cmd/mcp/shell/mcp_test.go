package shell

import (
	"context"
	"testing"

	mcpTest "github.com/landmaster135/devbox/internal/mcp_infra_official/infrastructures/testutil"
	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
)

func TestShellServer_RejectsEmptyCommand(t *testing.T) {
	ctx := context.Background()
	s, err := createServer()
	if err != nil {
		t.Fatal(err)
	}
	cs := mcpTest.Connect(t, ctx, s)
	result, err := cs.CallTool(ctx, &mcpInfraUsecases.CallToolParams{Name: "execute", Arguments: map[string]any{"command": []string{}}})
	if err != nil || result == nil || !result.IsError {
		t.Fatalf("result: %#v, %v", result, err)
	}
}
