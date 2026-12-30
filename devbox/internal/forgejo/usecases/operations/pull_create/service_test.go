package pull_create

import (
	"strings"
	"testing"

	forgejo "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v3"
	"github.com/landmaster135/devbox/internal/forgejo/usecases/test_support"
)

func TestService_Execute_Normal(t *testing.T) {
	server, called := testSupport.NewForgejoTestServer(map[string]testSupport.HandlerResponse{
		"POST /api/v1/repos/alice/project/pulls": {Status: 201, Body: `{"number":8,"title":"Fix","state":"open","html_url":"https://example.com/alice/project/pulls/8"}`},
	})
	defer server.Close()
	client, err := forgejo.NewClient(server.URL, forgejo.SetHTTPClient(server.Client()), forgejo.SetToken("test"), forgejo.SetForgejoVersion(""))
	if err != nil {
		t.Fatal(err)
	}
	pr, err := NewService(client, "alice").Execute("project", "Fix", "topic", "main", "details")
	if err != nil {
		t.Fatal(err)
	}
	if pr == nil || pr.Index != 8 || pr.Title != "Fix" || pr.HTMLURL != "https://example.com/alice/project/pulls/8" {
		t.Fatalf("unexpected PR: %#v", pr)
	}
	if !called("POST /api/v1/repos/alice/project/pulls") {
		t.Fatal("PR creation was not requested")
	}
}

func TestService_Execute_InvalidInput(t *testing.T) {
	for _, tc := range []struct {
		name, username, repo, title, head, base, want string
	}{
		{"username", " ", "project", "Fix", "topic", "main", "username is required"},
		{"repo", "alice", " ", "Fix", "topic", "main", "repo is required"},
		{"title", "alice", "project", " ", "topic", "main", "title is required"},
		{"head", "alice", "project", "Fix", " ", "main", "head is required"},
		{"base", "alice", "project", "Fix", "topic", " ", "base is required"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewService(nil, tc.username).Execute(tc.repo, tc.title, tc.head, tc.base, "")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestService_Execute_APIError(t *testing.T) {
	server, _ := testSupport.NewForgejoTestServer(map[string]testSupport.HandlerResponse{
		"POST /api/v1/repos/alice/project/pulls": {Status: 403, Body: `{"message":"forbidden"}`},
	})
	defer server.Close()
	client, err := forgejo.NewClient(server.URL, forgejo.SetHTTPClient(server.Client()), forgejo.SetForgejoVersion(""))
	if err != nil {
		t.Fatal(err)
	}
	_, err = NewService(client, "alice").Execute("project", "Fix", "topic", "main", "")
	if err == nil || !strings.Contains(err.Error(), "pull request の作成に失敗しました") {
		t.Fatalf("error = %v", err)
	}
}
