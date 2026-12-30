package google

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

type driveTransport struct {
	query      string
	failSearch bool
}

func (r *driveTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	var body string
	status := http.StatusOK
	switch {
	case strings.HasSuffix(req.URL.Path, "/files"):
		if r.failSearch {
			return nil, fmt.Errorf("search transport error")
		}
		r.query = req.URL.Query().Get("q")
		body = `{"files":[{"name":"sample","mimeType":"text/plain"}]}`
	case strings.HasSuffix(req.URL.Path, "/bad-export/export"):
		status = http.StatusInternalServerError
		body = `{"error":{"code":500,"message":"export failed"}}`
	case strings.HasSuffix(req.URL.Path, "/bad-download") && req.URL.Query().Get("alt") == "media":
		status = http.StatusInternalServerError
		body = `{"error":{"code":500,"message":"download failed"}}`
	case strings.HasSuffix(req.URL.Path, "/drawing/export"):
		if req.URL.Query().Get("mimeType") != "image/png" {
			return nil, fmt.Errorf("incorrect export type")
		}
		body = "\x00\xff"
	case req.URL.Query().Get("alt") == "media":
		body = "hello"
	case strings.HasSuffix(req.URL.Path, "/drawing"), strings.HasSuffix(req.URL.Path, "/bad-export"):
		body = `{"mimeType":"application/vnd.google-apps.drawing"}`
	case strings.HasSuffix(req.URL.Path, "/text"), strings.HasSuffix(req.URL.Path, "/bad-download"):
		body = `{"mimeType":"text/plain"}`
	default:
		status = http.StatusNotFound
		body = `{"error":{"code":404,"message":"missing"}}`
	}
	return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
}

func TestDriveRepository_SearchAndRead_Normal(t *testing.T) {
	ctx := context.Background()
	transport := &driveTransport{}
	service, err := drive.NewService(ctx, option.WithHTTPClient(&http.Client{Transport: transport}), option.WithEndpoint("https://drive.test/"))
	if err != nil {
		t.Fatal(err)
	}
	repository := NewDriveRepositoryWithService(service)
	files, err := repository.Search(ctx, `a\b'c`)
	if err != nil || len(files) != 1 || files[0].Name != "sample" {
		t.Fatalf("files: %#v, %v", files, err)
	}
	if transport.query != `fullText contains 'a\\b\'c'` {
		t.Fatalf("query: %q", transport.query)
	}
	for _, tc := range []struct{ id, content, mime string }{
		{"text", "hello", "text/plain"}, {"drawing", "\x00\xff", "image/png"},
	} {
		content, mime, err := repository.Read(ctx, tc.id)
		if err != nil || string(content) != tc.content || mime != tc.mime {
			t.Fatalf("read %s: %q, %s, %v", tc.id, content, mime, err)
		}
	}
	if _, _, err := repository.Read(ctx, "missing"); err == nil {
		t.Fatal("expected metadata error")
	}
	for _, id := range []string{"bad-download", "bad-export"} {
		if _, _, err := repository.Read(ctx, id); err == nil {
			t.Fatalf("expected %s error", id)
		}
	}
	transport.failSearch = true
	if _, err := repository.Search(ctx, "query"); err == nil {
		t.Fatal("expected search error")
	}
}
