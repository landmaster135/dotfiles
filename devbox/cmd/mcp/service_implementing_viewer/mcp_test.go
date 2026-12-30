package service_implementing_viewer

import (
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestServiceImplementingViewer_BusinessError(t *testing.T) {
	ctx := context.Background()
	s, err := createServer()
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
	result, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "get_service_implementing_status", Arguments: map[string]any{"operation": "output", "root_dir": ".", "target_dirs": " "}})
	if err != nil || result == nil || !result.IsError {
		t.Fatalf("result: %#v, %v", result, err)
	}
}
