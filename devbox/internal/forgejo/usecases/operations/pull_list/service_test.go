package pull_list

import (
	"fmt"
	"strings"
	"testing"

	forgejo "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v3"
	"github.com/landmaster135/devbox/internal/forgejo/usecases/test_support"
)

func TestService_Execute_Normal(t *testing.T) {
	for _, tc := range []struct {
		name, state, body string
		page, limit       int
		wantCount         int
	}{
		{"open", "open", `[{"number":7,"title":"first","state":"open"}]`, 1, 30, 1},
		{"closed", "closed", `[]`, 2, 100, 0},
		{"all", "all", `[]`, 3, 1, 0},
		{"null response", "open", `null`, 1, 30, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server, called := testSupport.NewForgejoTestServer(map[string]testSupport.HandlerResponse{
				"GET /api/v1/repos/alice/project/pulls": {Status: 200, Body: tc.body},
			})
			defer server.Close()
			client, err := forgejo.NewClient(server.URL, forgejo.SetHTTPClient(server.Client()), forgejo.SetToken("test"), forgejo.SetForgejoVersion(""))
			if err != nil {
				t.Fatal(err)
			}
			items, err := NewService(client, "alice").Execute("project", tc.state, tc.page, tc.limit)
			if err != nil {
				t.Fatal(err)
			}
			if items == nil || len(items) != tc.wantCount {
				t.Fatalf("items = %#v, want %d items", items, tc.wantCount)
			}
			if tc.wantCount == 1 && (items[0].Index != 7 || items[0].Title != "first") {
				t.Fatalf("unexpected PR: %#v", items[0])
			}
			query := fmtQuery(tc.page, tc.limit, tc.state)
			if !called("GET /api/v1/repos/alice/project/pulls?" + query) {
				t.Errorf("expected query %s", query)
			}
		})
	}
}

func fmtQuery(page, limit int, state string) string {
	return fmt.Sprintf("limit=%d&page=%d&state=%s", limit, page, state)
}

func TestService_Execute_InvalidInput(t *testing.T) {
	for _, tc := range []struct {
		name, username, repo, state string
		page, limit                 int
		want                        string
	}{
		{"missing username", " ", "project", "open", 1, 30, "username and repo"},
		{"missing repo", "alice", " ", "open", 1, 30, "username and repo"},
		{"bad state", "alice", "project", "merged", 1, 30, "invalid state"},
		{"zero page", "alice", "project", "open", 0, 30, "page must"},
		{"zero limit", "alice", "project", "open", 1, 0, "page must"},
		{"large limit", "alice", "project", "open", 1, 101, "page must"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewService(nil, tc.username).Execute(tc.repo, tc.state, tc.page, tc.limit)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestService_Execute_APIError(t *testing.T) {
	server, _ := testSupport.NewForgejoTestServer(map[string]testSupport.HandlerResponse{
		"GET /api/v1/repos/alice/project/pulls": {Status: 403, Body: `{"message":"forbidden"}`},
	})
	defer server.Close()
	client, err := forgejo.NewClient(server.URL, forgejo.SetHTTPClient(server.Client()), forgejo.SetForgejoVersion(""))
	if err != nil {
		t.Fatal(err)
	}
	_, err = NewService(client, "alice").Execute("project", "open", 1, 30)
	if err == nil || !strings.Contains(err.Error(), "pull request 一覧の取得に失敗しました") {
		t.Fatalf("error = %v", err)
	}
}
