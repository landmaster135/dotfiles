package usecases

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/config"
	"github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/infrastructures/mark3labs"
)

func TestService_NewService_DefaultAdapter_Normal(t *testing.T) {
	t.Parallel()

	service := NewService(nil)
	if service == nil {
		t.Fatal("service is nil")
	}
	if service.Mark3labs() == nil {
		t.Fatal("adapter is nil")
	}
}

func TestService_ExtendedToolSchema_Normal(t *testing.T) {
	t.Parallel()
	a := NewService(nil).Mark3labs()
	tool := a.NewTool("example",
		a.WithString("kind", a.Enum("a", "b"), a.Pattern("^[ab]$")),
		a.WithNumber("count", a.Min(1)),
		a.WithArray("items", a.Items(map[string]any{"type": "string"})),
		a.WithBoolean("enabled"),
		a.WithObject("options"),
		a.WithReadOnlyHintAnnotation(true),
		a.WithIdempotentHintAnnotation(true),
	)
	data, err := json.Marshal(tool)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		InputSchema struct {
			Properties map[string]map[string]any `json:"properties"`
		} `json:"inputSchema"`
		Annotations map[string]bool `json:"annotations"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	want := map[string]map[string]any{
		"kind":    {"type": "string", "enum": []any{"a", "b"}, "pattern": "^[ab]$"},
		"count":   {"type": "number", "minimum": float64(1)},
		"items":   {"type": "array", "items": map[string]any{"type": "string"}},
		"enabled": {"type": "boolean"},
		"options": {"type": "object", "properties": map[string]any{}},
	}
	if !reflect.DeepEqual(decoded.InputSchema.Properties, want) {
		t.Fatalf("unexpected schema: got=%v want=%v", decoded.InputSchema.Properties, want)
	}
	if !decoded.Annotations["readOnlyHint"] || !decoded.Annotations["idempotentHint"] {
		t.Fatalf("unexpected annotations: %v", decoded.Annotations)
	}
	result := a.FormatNumberResult(12.345)
	content, ok := result.Content[0].(TextContent)
	if !ok || content.Text != "12.35" {
		t.Fatalf("unexpected number result: %#v", result.Content)
	}
}

func TestService_ResourceRegistration_Normal(t *testing.T) {
	t.Parallel()
	a := NewService(nil).Mark3labs()
	s := a.NewMCPServer("test", "1.0", a.WithResourceCapabilities(true, true))
	resource := a.NewResource("example:///item", "Example", a.WithResourceDescription("description"), a.WithMIMEType("text/plain"))
	a.AddResource(s, resource, func(ctx context.Context, request ReadResourceRequest) ([]ResourceContents, error) {
		return []ResourceContents{TextResourceContents{URI: request.Params.URI, MIMEType: "text/plain", Text: "hello"}}, nil
	})
	for _, tc := range []struct {
		request string
		want    string
	}{
		{`{"jsonrpc":"2.0","id":1,"method":"resources/list"}`, `{"resources":[{"uri":"example:///item","name":"Example","description":"description","mimeType":"text/plain"}]}`},
		{`{"jsonrpc":"2.0","id":2,"method":"resources/read","params":{"uri":"example:///item"}}`, `{"contents":[{"uri":"example:///item","mimeType":"text/plain","text":"hello"}]}`},
	} {
		response, err := json.Marshal(s.HandleMessage(context.Background(), json.RawMessage(tc.request)))
		if err != nil {
			t.Fatal(err)
		}
		var got struct {
			Result json.RawMessage `json:"result"`
		}
		if err := json.Unmarshal(response, &got); err != nil {
			t.Fatal(err)
		}
		var actual, expected any
		if err := json.Unmarshal(got.Result, &actual); err != nil {
			t.Fatalf("response %s: %v", response, err)
		}
		if err := json.Unmarshal([]byte(tc.want), &expected); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(actual, expected) {
			t.Fatalf("response %s: got=%v want=%v", tc.request, actual, expected)
		}
	}
}

func TestService_NewService_InjectedAdapter_Normal(t *testing.T) {
	t.Parallel()

	expectedAdapter := mark3labs.NewAdapterWithServeStdioFunc(func(s *config.MCPServer) error {
		return nil
	})

	service := NewService(expectedAdapter)
	if service == nil {
		t.Fatal("service is nil")
	}
	if service.Mark3labs() != expectedAdapter {
		t.Fatal("injected adapter was not used")
	}
}
