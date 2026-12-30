package everart

import (
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestEverArtServer_Registration(t *testing.T) {
	t.Setenv("EVERART_API_KEY", "")
	ctx := context.Background()
	s, err := createEverArtServer()
	if err != nil {
		t.Fatal(err)
	}
	st, ct := mcp.NewInMemoryTransports()
	ss, err := s.Connect(ctx, st, nil)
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
	if err != nil || len(tools.Tools) != 1 || tools.Tools[0].Name != "generate_image" {
		t.Fatalf("tools: %#v, %v", tools, err)
	}
	result, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "generate_image", Arguments: map[string]any{}})
	if err == nil && (result == nil || !result.IsError) {
		t.Fatalf("missing prompt: %#v", result)
	}
}
