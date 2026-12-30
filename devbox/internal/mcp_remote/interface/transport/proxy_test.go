package transport

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
	"time"

	"github.com/landmaster135/devbox/internal/mcp_remote/config"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func connectTestServer(t *testing.T, server *mcp.Server) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	ss, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ss.Close() })
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	cs, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

func TestProxyTransport_Connect_TimeoutFallsBack(t *testing.T) {
	server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	handler := mcp.NewSSEHandler(func(*http.Request) *mcp.Server { return server }, nil)
	httpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/" && r.URL.Query().Get("sessionid") == "" {
			_, _ = io.Copy(io.Discard, r.Body)
			select {
			case <-r.Context().Done():
			case <-time.After(time.Second):
			}
			return
		}
		handler.ServeHTTP(w, r)
	}))
	defer httpServer.Close()
	proxy := NewProxyTransport(&config.Config{ServerURL: httpServer.URL, TransportStrategy: config.TransportHTTPFirst})
	proxy.connectTimeout = 100 * time.Millisecond
	session, err := proxy.connect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Stop()
	defer session.Close()
}

func TestProxyTransport_CallTool_LongRunning(t *testing.T) {
	for _, strategy := range []config.TransportStrategy{config.TransportHTTPOnly, config.TransportSSEOnly} {
		t.Run(string(strategy), func(t *testing.T) {
			server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "1"}, nil)
			server.AddTool(&mcp.Tool{Name: "slow", InputSchema: map[string]any{"type": "object"}}, func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				time.Sleep(250 * time.Millisecond)
				return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "ok"}}}, nil
			})
			var handler http.Handler
			if strategy == config.TransportSSEOnly {
				handler = mcp.NewSSEHandler(func(*http.Request) *mcp.Server { return server }, nil)
			} else {
				handler = mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, nil)
			}
			httpServer := httptest.NewServer(handler)
			defer httpServer.Close()
			proxy := NewProxyTransport(&config.Config{ServerURL: httpServer.URL, TransportStrategy: strategy})
			proxy.connectTimeout = 100 * time.Millisecond
			session, err := proxy.connect(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			defer proxy.Stop()
			defer session.Close()
			result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "slow"})
			if err != nil || result == nil || result.IsError {
				t.Fatalf("result: %#v, %v", result, err)
			}
		})
	}
}

func TestProxyTransport_Connect_HTTPAndSSE(t *testing.T) {
	for _, tc := range []struct {
		name     string
		sse      bool
		strategy config.TransportStrategy
	}{
		{"http-only", false, config.TransportHTTPOnly},
		{"sse-only", true, config.TransportSSEOnly},
		{"http-first-fallback", true, config.TransportHTTPFirst},
		{"sse-first-fallback", false, config.TransportSSEFirst},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := mcp.NewServer(&mcp.Implementation{Name: "upstream", Version: "1"}, nil)
			server.AddTool(&mcp.Tool{Name: "example", InputSchema: map[string]any{"type": "object"}}, func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "ok"}}}, nil
			})
			var handler http.Handler
			if tc.sse {
				handler = mcp.NewSSEHandler(func(*http.Request) *mcp.Server { return server }, nil)
			} else {
				handler = mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, nil)
			}
			httpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer test" {
					http.Error(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				handler.ServeHTTP(w, r)
			}))
			defer httpServer.Close()
			proxy := NewProxyTransport(&config.Config{ServerURL: httpServer.URL, TransportStrategy: tc.strategy, Headers: map[string]string{"Authorization": "Bearer test"}})
			session, err := proxy.connect(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			defer proxy.Stop()
			defer session.Close()
			tools, err := session.ListTools(context.Background(), nil)
			if err != nil || len(tools.Tools) != 1 {
				t.Fatalf("tools: %#v, %v", tools, err)
			}
		})
	}
}

func TestProxyTransport_NewServer_ForwardsTool(t *testing.T) {
	ctx := context.Background()
	upstream := mcp.NewServer(&mcp.Implementation{Name: "upstream", Version: "1"}, nil)
	schema := map[string]any{"type": "object", "properties": map[string]any{"text": map[string]any{"type": "string"}}, "required": []string{"text"}}
	upstream.AddTool(&mcp.Tool{Name: "echo", Description: "Echo", InputSchema: schema}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args struct {
			Text string `json:"text"`
		}
		if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
			return nil, err
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: args.Text}}, IsError: true}, nil
	})
	remote := connectTestServer(t, upstream)
	proxy, err := (&ProxyTransport{}).newServer(ctx, remote)
	if err != nil {
		t.Fatal(err)
	}
	local := connectTestServer(t, proxy)
	listed, err := local.ListTools(ctx, nil)
	if err != nil || len(listed.Tools) != 1 {
		t.Fatalf("list tools: %v, %v", listed, err)
	}
	if listed.Tools[0].Name != "echo" || listed.Tools[0].Description != "Echo" {
		t.Fatalf("tool: %#v", listed.Tools[0])
	}
	encoded, err := json.Marshal(listed.Tools[0].InputSchema)
	if err != nil {
		t.Fatal(err)
	}
	var actual, expected any
	if err := json.Unmarshal(encoded, &actual); err != nil {
		t.Fatal(err)
	}
	want, _ := json.Marshal(schema)
	if err := json.Unmarshal(want, &expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("schema: %s", encoded)
	}
	result, err := local.CallTool(ctx, &mcp.CallToolParams{Name: "echo", Arguments: map[string]any{"text": "hello"}})
	if err != nil {
		t.Fatal(err)
	}
	text, ok := result.Content[0].(*mcp.TextContent)
	if !ok || text.Text != "hello" || !result.IsError {
		t.Fatalf("result: %#v", result)
	}
}

type captureTransport struct{ header http.Header }

func (c *captureTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	c.header = r.Header
	return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Header: make(http.Header)}, nil
}

func TestHeaderTransport_Origin(t *testing.T) {
	origin, _ := url.Parse("https://example.test")
	base := &captureTransport{}
	tr := &headerTransport{base: base, origin: origin, headers: map[string]string{"Authorization": "secret"}}
	for _, tc := range []struct{ endpoint, want string }{{"https://example.test/path", "secret"}, {"https://other.test/path", ""}} {
		req, _ := http.NewRequest(http.MethodGet, tc.endpoint, nil)
		if _, err := tr.RoundTrip(req); err != nil {
			t.Fatal(err)
		}
		if got := base.header.Get("Authorization"); got != tc.want {
			t.Errorf("%s: got %q", tc.endpoint, got)
		}
	}
}
