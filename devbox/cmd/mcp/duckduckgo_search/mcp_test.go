package duckduckgo_search

import (
	"context"
	"testing"

	usecases "github.com/landmaster135/devbox/internal/duckduckgo_search/usecases"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestDuckDuckGoServer_Protocol(t *testing.T) {
	ctx := context.Background()
	s, err := createDuckDuckGoSearchServer()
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
	if err != nil || len(tools.Tools) != 2 {
		t.Fatalf("tools: %#v, %v", tools, err)
	}
	result, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "duckduckgo_web_search", Arguments: map[string]any{}})
	if err == nil && (result == nil || !result.IsError) {
		t.Fatalf("missing query: %#v", result)
	}
}

// TestServiceIntegration はサービス統合のテストです
func TestServiceIntegration(t *testing.T) {
	service := usecases.NewDuckDuckGoSearchService()
	if service == nil {
		t.Error("NewDuckDuckGoSearchService should not return nil")
	}
}

// TestBuildDuckDuckGoSearchServer はBuildDuckDuckGoSearchServer関数のテストです
func TestBuildDuckDuckGoSearchServer(t *testing.T) {
	// この関数は実際にサーバーを起動するため、テストでは呼び出さない
}
