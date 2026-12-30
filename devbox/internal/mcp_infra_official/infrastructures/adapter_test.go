package infrastructures

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestSDKAdapter_AddTool_ValidatesArguments(t *testing.T) {
	ctx := context.Background()
	a := NewAdapter()
	server := a.NewServer("test", "1")
	called := false
	err := a.AddTool(server, &mcp.Tool{Name: "sample", InputSchema: map[string]any{
		"type": "object", "properties": map[string]any{"name": map[string]any{"type": "string"}}, "required": []string{"name"},
	}}, func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		called = true
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "ok"}}}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	err = a.AddTool(server, &mcp.Tool{Name: "empty", InputSchema: map[string]any{"type": "object"}}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if string(req.Params.Arguments) != "{}" {
			t.Errorf("arguments: %s", req.Params.Arguments)
		}
		return nil, fmt.Errorf("business failure")
	})
	if err != nil {
		t.Fatal(err)
	}
	s, c := mcp.NewInMemoryTransports()
	ss, err := server.Connect(ctx, s, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1"}, nil)
	cs, err := client.Connect(ctx, c, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	result, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "sample", Arguments: map[string]any{}})
	if err == nil && (result == nil || !result.IsError) {
		t.Fatalf("expected invalid arguments error: %#v", result)
	}
	if called {
		t.Fatal("handler was called for invalid arguments")
	}
	result, err = cs.CallTool(ctx, &mcp.CallToolParams{Name: "sample", Arguments: map[string]any{"name": "ok"}})
	if err != nil || result.IsError || !called {
		t.Fatalf("valid call: %#v, %v", result, err)
	}
	result, err = cs.CallTool(ctx, &mcp.CallToolParams{Name: "empty"})
	if err != nil || result == nil || !result.IsError {
		t.Fatalf("business error: %#v, %v", result, err)
	}
}

func TestSDKAdapter_IntegerNotation(t *testing.T) {
	ctx := context.Background()
	a := NewAdapter()
	s := a.NewServer("test", "1")
	err := a.AddTool(s, &mcp.Tool{Name: "int", InputSchema: map[string]any{"type": "object", "properties": map[string]any{"depth": map[string]any{"type": "integer"}}}}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args struct {
			Depth int `json:"depth"`
		}
		if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
			return nil, err
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprint(args.Depth)}}}, nil
	})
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
	for _, raw := range []string{`{"depth":2.0}`, `{"depth":2e0}`, `{"depth":0}`} {
		result, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "int", Arguments: json.RawMessage(raw)})
		if err != nil || result == nil || result.IsError {
			t.Fatalf("%s: %#v, %v", raw, result, err)
		}
		want := "2"
		if raw == `{"depth":0}` {
			want = "0"
		}
		if result.Content[0].(*mcp.TextContent).Text != want {
			t.Fatalf("%s: %#v", raw, result)
		}
	}
	result, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "int", Arguments: json.RawMessage(`{"depth":1e100}`)})
	if err == nil && (result == nil || !result.IsError) {
		t.Fatalf("huge integer accepted: %#v", result)
	}
}

func TestSDKAdapter_AddRawTool_RejectsInvalidSchema(t *testing.T) {
	a := NewAdapter()
	server := a.NewServer("test", "1")
	tool := &mcp.Tool{Name: "bad", InputSchema: map[string]any{"type": "string"}}
	if err := a.AddRawTool(server, tool, func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) { return nil, nil }); err == nil {
		t.Fatal("expected invalid schema error")
	}
	if err := a.AddTool(server, tool, func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) { return nil, nil }); err == nil {
		t.Fatal("expected invalid schema error")
	}
	if err := a.AddRawTool(server, nil, func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) { return nil, nil }); err == nil {
		t.Fatal("expected missing tool error")
	}
	if err := a.AddRawTool(server, &mcp.Tool{Name: "x", InputSchema: map[string]any{"type": "object"}}, nil); err == nil {
		t.Fatal("expected missing handler error")
	}
	if err := a.AddTool(server, &mcp.Tool{Name: "x", InputSchema: map[string]any{"type": "object"}}, nil); err == nil {
		t.Fatal("expected missing handler error")
	}
	if err := a.AddTool(nil, &mcp.Tool{Name: "x", InputSchema: map[string]any{"type": "object"}}, func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) { return nil, nil }); err == nil {
		t.Fatal("expected missing server error")
	}
}

func TestNewTool_SchemaConstraints(t *testing.T) {
	minimum := float64(1)
	tool := NewTool("sample", "sample tool",
		Property{Name: "kind", Type: "string", Required: true, Description: "kind", Enum: []string{"a", "b"}, Pattern: "^[ab]$"},
		Property{Name: "count", Type: "number", Minimum: &minimum},
		Property{Name: "items", Type: "array", Items: map[string]any{"type": "string"}},
	)
	schema := tool.InputSchema.(map[string]any)
	props := schema["properties"].(map[string]any)
	if tool.Name != "sample" || tool.Description != "sample tool" || len(props) != 3 {
		t.Fatalf("tool: %#v", tool)
	}
	if got := props["kind"].(map[string]any); got["pattern"] != "^[ab]$" || len(got["enum"].([]string)) != 2 {
		t.Fatalf("kind: %#v", got)
	}
	if got := props["count"].(map[string]any)["minimum"]; got != minimum {
		t.Fatalf("minimum: %#v", got)
	}
	if got := props["items"].(map[string]any)["items"].(map[string]any)["type"]; got != "string" {
		t.Fatalf("items: %#v", got)
	}
}

func TestSDKAdapter_PromptAndResource(t *testing.T) {
	ctx := context.Background()
	a := NewAdapter()
	s := a.NewServer("test", "1")
	a.AddPrompt(s, &mcp.Prompt{Name: "prompt"}, func(context.Context, *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		return &mcp.GetPromptResult{Messages: []*mcp.PromptMessage{{Role: "assistant", Content: &mcp.TextContent{Text: "hello"}}}}, nil
	})
	a.AddResource(s, &mcp.Resource{URI: "example:///one", Name: "one"}, func(context.Context, *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: "example:///one", Text: "content"}}}, nil
	})
	a.AddResourceTemplate(s, &mcp.ResourceTemplate{URITemplate: "example:///{name}", Name: "template"}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: req.Params.URI, Text: "template content"}}}, nil
	})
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
	prompt, err := cs.GetPrompt(ctx, &mcp.GetPromptParams{Name: "prompt"})
	if err != nil || len(prompt.Messages) != 1 {
		t.Fatalf("prompt: %#v, %v", prompt, err)
	}
	resource, err := cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: "example:///one"})
	if err != nil || len(resource.Contents) != 1 || resource.Contents[0].Text != "content" {
		t.Fatalf("resource: %#v, %v", resource, err)
	}
	resource, err = cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: "example:///two"})
	if err != nil || len(resource.Contents) != 1 || resource.Contents[0].Text != "template content" {
		t.Fatalf("resource template: %#v, %v", resource, err)
	}
}
