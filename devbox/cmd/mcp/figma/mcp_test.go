package figma

import (
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestFigmaServer_InvalidNode(t *testing.T) {
	t.Setenv("FIGMA_API_KEY", "")
	ctx := context.Background()
	s, err := createFigmaServer()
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
	result, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "download_figma_images", Arguments: map[string]any{"fileKey": "x", "localPath": ".", "nodes": []any{map[string]any{"nodeId": 123}}}})
	if err != nil || result == nil || !result.IsError {
		t.Fatalf("result: %#v, %v", result, err)
	}
}
