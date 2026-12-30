package github

import (
	"context"
	"encoding/json"
	"testing"

	mcpTest "github.com/landmaster135/devbox/internal/mcp_infra_official/infrastructures/testutil"
	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
)

func marshalArgs(args any) json.RawMessage { raw, _ := json.Marshal(args); return raw }

func TestGitHubServer_Registration(t *testing.T) {
	t.Setenv("GITHUB_PERSONAL_ACCESS_TOKEN", "")
	ctx := context.Background()
	s, err := createGitHubServer()
	if err != nil {
		t.Fatal(err)
	}
	cs := mcpTest.Connect(t, ctx, s)
	tools, err := cs.ListTools(ctx, nil)
	if err != nil || len(tools.Tools) != 20 {
		t.Fatalf("tools: %#v, %v", tools, err)
	}
	result, err := cs.CallTool(ctx, &mcpInfraUsecases.CallToolParams{Name: "create_issue", Arguments: map[string]any{"owner": "a", "repo": "b", "title": "x", "labels": []int{1}}})
	if err == nil && (result == nil || !result.IsError) {
		t.Fatalf("invalid labels: %#v", result)
	}
}
