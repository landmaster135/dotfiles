package gdrive

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/landmaster135/devbox/internal/gdrive/infrastructures/google"
	"github.com/landmaster135/devbox/internal/gdrive/usecases"
	mcpTest "github.com/landmaster135/devbox/internal/mcp_infra_official/infrastructures/testutil"
	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

type mockDriveTransport struct{}

func (mockDriveTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	var body string
	if req.URL.Query().Get("alt") == "media" {
		if strings.HasSuffix(req.URL.Path, "/binary") {
			body = "\x00\x01\xff"
		} else {
			body = "hello"
		}
	} else if strings.HasSuffix(req.URL.Path, "/binary") {
		body = `{"mimeType":"application/octet-stream"}`
	} else if strings.HasSuffix(req.URL.Path, "/text") {
		body = `{"mimeType":"text/plain"}`
	} else if strings.HasSuffix(req.URL.Path, "/files") {
		body = `{"files":[{"name":"sample","mimeType":"text/plain"}]}`
	} else {
		return nil, fmt.Errorf("unexpected Drive request: %s", req.URL)
	}
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
}

func TestGoogleDriveServer_Resources(t *testing.T) {
	ctx := context.Background()
	service, err := drive.NewService(ctx, option.WithHTTPClient(&http.Client{Transport: mockDriveTransport{}}), option.WithEndpoint("https://drive.test/"))
	if err != nil {
		t.Fatal(err)
	}
	driveService := usecases.NewService(nil, google.NewDriveRepositoryWithService(service))
	s, err := createGoogleDriveServer(driveService)
	if err != nil {
		t.Fatal(err)
	}
	cs := mcpTest.Connect(t, ctx, s)
	search, err := cs.CallTool(ctx, &mcpInfraUsecases.CallToolParams{Name: "search", Arguments: map[string]any{"query": "sample"}})
	if err != nil || search == nil || search.IsError || len(search.Content) != 1 {
		t.Fatalf("search: %#v, %v", search, err)
	}
	text, ok := search.Content[0].(*mcpInfraUsecases.TextContent)
	if !ok || text.Text != "Found 1 files:\nsample (text/plain)\n" {
		t.Fatalf("search content: %#v", search.Content)
	}
	for _, tc := range []struct{ uri, text, blob string }{{"gdrive:///", "Google Drive", ""}, {"gdrive:///text", "hello", ""}, {"gdrive:///binary", "", "\x00\x01\xff"}} {
		t.Run(tc.uri, func(t *testing.T) {
			result, err := cs.ReadResource(ctx, &mcpInfraUsecases.ReadResourceParams{URI: tc.uri})
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Contents) != 1 || result.Contents[0].Text != tc.text || string(result.Contents[0].Blob) != tc.blob {
				t.Fatalf("contents: %#v", result.Contents)
			}
		})
	}
	if _, err := driveService.ReadResource(ctx, "gdrive:///a/b"); err == nil {
		t.Fatal("expected invalid URI error")
	}
}
