package everart

import (
	"context"
	"testing"

	mcpTest "github.com/landmaster135/devbox/internal/mcp_infra_official/infrastructures/testutil"
	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
)

func TestEverArtServer_Registration(t *testing.T) {
	t.Setenv("EVERART_API_KEY", "")
	ctx := context.Background()
	s, err := createEverArtServer()
	if err != nil {
		t.Fatal(err)
	}
	cs := mcpTest.Connect(t, ctx, s)
	tools, err := cs.ListTools(ctx, nil)
	if err != nil || len(tools.Tools) != 1 || tools.Tools[0].Name != "generate_image" {
		t.Fatalf("tools: %#v, %v", tools, err)
	}
	result, err := cs.CallTool(ctx, &mcpInfraUsecases.CallToolParams{Name: "generate_image", Arguments: map[string]any{}})
	if err == nil && (result == nil || !result.IsError) {
		t.Fatalf("missing prompt: %#v", result)
	}
}
