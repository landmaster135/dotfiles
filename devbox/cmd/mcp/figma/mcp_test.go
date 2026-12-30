package figma

import (
	"context"
	"testing"

	mcpTest "github.com/landmaster135/devbox/internal/mcp_infra_official/infrastructures/testutil"
	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
)

func TestFigmaServer_InvalidNode(t *testing.T) {
	t.Setenv("FIGMA_API_KEY", "")
	ctx := context.Background()
	s, err := createFigmaServer()
	if err != nil {
		t.Fatal(err)
	}
	cs := mcpTest.Connect(t, ctx, s)
	result, err := cs.CallTool(ctx, &mcpInfraUsecases.CallToolParams{Name: "download_figma_images", Arguments: map[string]any{"fileKey": "x", "localPath": ".", "nodes": []any{map[string]any{"nodeId": 123}}}})
	if err != nil || result == nil || !result.IsError {
		t.Fatalf("result: %#v, %v", result, err)
	}
}
