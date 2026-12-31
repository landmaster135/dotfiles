package service_implementing_viewer

import (
	"context"
	"testing"

	mcpTest "github.com/landmaster135/devbox/internal/mcp_infra_official/infrastructures/testutil"
	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
)

func TestServiceImplementingViewer_BusinessError(t *testing.T) {
	ctx := context.Background()
	s, err := createServer()
	if err != nil {
		t.Fatal(err)
	}
	cs := mcpTest.Connect(t, ctx, s)
	result, err := cs.CallTool(ctx, &mcpInfraUsecases.CallToolParams{Name: "get_service_implementing_status", Arguments: map[string]any{"operation": "output", "root_dir": ".", "target_dirs": " "}})
	if err != nil || result == nil || !result.IsError {
		t.Fatalf("result: %#v, %v", result, err)
	}
}
