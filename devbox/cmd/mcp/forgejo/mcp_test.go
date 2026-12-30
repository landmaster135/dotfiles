package forgejo

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	usecases "github.com/landmaster135/devbox/internal/forgejo/usecases"
	mcpTest "github.com/landmaster135/devbox/internal/mcp_infra_official/infrastructures/testutil"
	mcp "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestForgejoServer_Operations(t *testing.T) {
	client := &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Authorization") != "token secret" {
			t.Errorf("authorization = %q", r.Header.Get("Authorization"))
		}
		var body string
		switch {
		case r.Method == "GET" && r.URL.Path == "/api/v1/users/alice/repos":
			body = `[{"name":"repo","full_name":"alice/repo"}]`
		case r.Method == "GET" && r.URL.Path == "/api/v1/repos/alice/repo/issues":
			body = `[]`
		case r.Method == "GET" && r.URL.Path == "/api/v1/repos/alice/repo/pulls":
			if r.URL.Query().Get("state") != "open" || r.URL.Query().Get("page") != "1" || r.URL.Query().Get("limit") != "30" {
				t.Errorf("query = %s", r.URL.RawQuery)
			}
			body = `[{"number":7,"title":"test","state":"open","html_url":"https://example.com/pr/7"}]`
		case r.Method == "POST" && r.URL.Path == "/api/v1/repos/alice/repo/pulls":
			var input map[string]any
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
				t.Error(err)
			}
			for k, want := range map[string]string{"title": "title", "head": "topic", "base": "main", "body": "text"} {
				if input[k] != want {
					t.Errorf("%s = %v", k, input[k])
				}
			}
			body = `{"number":8,"title":"title","state":"open","html_url":"https://example.com/pr/8"}`
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.String())
			return nil, fmt.Errorf("unexpected request")
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})}
	service, err := usecases.NewService(usecases.ServiceOptions{Host: "https://forgejo.example", Username: "alice", Token: "secret", HTTPClient: client})
	if err != nil {
		t.Fatal(err)
	}
	server, err := createServer(service)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	session := mcpTest.Connect(t, ctx, server)
	listed, err := session.ListTools(ctx, nil)
	if err != nil || len(listed.Tools) != 3 {
		t.Fatalf("tools: %v %v", listed, err)
	}
	for _, tool := range listed.Tools {
		schema, err := json.Marshal(tool.InputSchema)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(schema), `"owner"`) {
			t.Errorf("%s exposes owner in its schema: %s", tool.Name, schema)
		}
	}
	for _, tc := range []struct {
		name string
		args map[string]any
		want string
	}{
		{"list_issues", map[string]any{}, `[]`},
		{"list_pull_requests", map[string]any{"repo": "repo"}, `"number":7`},
		{"create_pull_request", map[string]any{"repo": "repo", "title": "title", "head": "topic", "base": "main", "body": "text"}, `"number":8`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: tc.name, Arguments: tc.args})
			if err != nil || res.IsError {
				t.Fatalf("call: %v %v", res, err)
			}
			text, ok := res.Content[0].(*mcp.TextContent)
			if !ok || !strings.Contains(text.Text, tc.want) {
				t.Fatalf("content: %#v", res.Content)
			}
		})
	}
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{"list_pull_requests", map[string]any{}},
		{"list_pull_requests", map[string]any{"repo": "repo", "state": "bad"}},
		{"list_pull_requests", map[string]any{"repo": "repo", "page": 0}},
		{"list_pull_requests", map[string]any{"repo": "repo", "per_page": 101}},
		{"list_pull_requests", map[string]any{"repo": 3}},
		{"create_pull_request", map[string]any{"repo": "repo", "title": " ", "head": "topic", "base": "main"}},
	} {
		res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: tc.name, Arguments: tc.args})
		if err == nil && (res == nil || !res.IsError) {
			t.Errorf("expected error for %s %v: %#v", tc.name, tc.args, res)
		}
	}
}

func TestForgejoServer_APIError(t *testing.T) {
	service, err := usecases.NewService(usecases.ServiceOptions{Host: "https://forgejo.example", Username: "alice", Token: "secret", HTTPClient: &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 403, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"message":"forbidden"}`)), Request: r}, nil
	})}})
	if err != nil {
		t.Fatal(err)
	}
	server, err := createServer(service)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	session := mcpTest.Connect(t, ctx, server)
	for _, name := range []string{"list_issues", "list_pull_requests", "create_pull_request"} {
		args := map[string]any{"repo": "repo", "title": "title", "head": "topic", "base": "main"}
		res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil || res == nil || !res.IsError {
			t.Errorf("%s: %v %v", name, res, err)
		}
	}
}
