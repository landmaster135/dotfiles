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

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
)

func connectTestServer(t *testing.T, ctx context.Context, server *mcpInfraUsecases.Server) *mcpInfraUsecases.ClientSession {
	t.Helper()
	adapter := mcpInfraUsecases.NewService(nil).Adapter()
	serverTransport, clientTransport := adapter.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = serverSession.Close() })
	client := adapter.NewClient("test", "1")
	clientSession, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = clientSession.Close() })
	return clientSession
}

func TestProxyTransport_Connect_TimeoutFallsBack(t *testing.T) {
	server := mcpInfraUsecases.NewService(nil).Adapter().NewServer("test", "1")
	handler := mcpInfraUsecases.NewService(nil).Adapter().NewSSEHandler(server)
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
	proxy := NewProxyTransport(Options{ServerURL: httpServer.URL, TransportStrategy: transportHTTPFirst})
	proxy.connectTimeout = 100 * time.Millisecond
	session, err := proxy.connect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Stop()
	defer session.Close()
}

func TestProxyTransport_CallTool_LongRunning(t *testing.T) {
	for _, strategy := range []string{transportHTTPOnly, transportSSEOnly} {
		t.Run(string(strategy), func(t *testing.T) {
			server := mcpInfraUsecases.NewService(nil).Adapter().NewServer("test", "1")
			server.AddTool(&mcpInfraUsecases.Tool{Name: "slow", InputSchema: map[string]any{"type": "object"}}, func(context.Context, *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
				time.Sleep(250 * time.Millisecond)
				return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: "ok"}}}, nil
			})
			var handler http.Handler
			if strategy == transportSSEOnly {
				handler = mcpInfraUsecases.NewService(nil).Adapter().NewSSEHandler(server)
			} else {
				handler = mcpInfraUsecases.NewService(nil).Adapter().NewStreamableHTTPHandler(server)
			}
			httpServer := httptest.NewServer(handler)
			defer httpServer.Close()
			proxy := NewProxyTransport(Options{ServerURL: httpServer.URL, TransportStrategy: strategy})
			proxy.connectTimeout = 100 * time.Millisecond
			session, err := proxy.connect(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			defer proxy.Stop()
			defer session.Close()
			result, err := session.CallTool(context.Background(), &mcpInfraUsecases.CallToolParams{Name: "slow"})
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
		strategy string
	}{
		{"http-only", false, transportHTTPOnly},
		{"sse-only", true, transportSSEOnly},
		{"http-first-fallback", true, transportHTTPFirst},
		{"sse-first-fallback", false, transportSSEFirst},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := mcpInfraUsecases.NewService(nil).Adapter().NewServer("upstream", "1")
			server.AddTool(&mcpInfraUsecases.Tool{Name: "example", InputSchema: map[string]any{"type": "object"}}, func(context.Context, *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
				return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: "ok"}}}, nil
			})
			var handler http.Handler
			if tc.sse {
				handler = mcpInfraUsecases.NewService(nil).Adapter().NewSSEHandler(server)
			} else {
				handler = mcpInfraUsecases.NewService(nil).Adapter().NewStreamableHTTPHandler(server)
			}
			httpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer test" {
					http.Error(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				handler.ServeHTTP(w, r)
			}))
			defer httpServer.Close()
			proxy := NewProxyTransport(Options{ServerURL: httpServer.URL, TransportStrategy: tc.strategy, Headers: map[string]string{"Authorization": "Bearer test"}})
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
	upstream := mcpInfraUsecases.NewService(nil).Adapter().NewServer("upstream", "1")
	schema := map[string]any{"type": "object", "properties": map[string]any{"text": map[string]any{"type": "string"}}, "required": []string{"text"}}
	upstream.AddTool(&mcpInfraUsecases.Tool{Name: "echo", Description: "Echo", InputSchema: schema}, func(ctx context.Context, req *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
		var args struct {
			Text string `json:"text"`
		}
		if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
			return nil, err
		}
		return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: args.Text}}, IsError: true}, nil
	})
	remote := connectTestServer(t, ctx, upstream)
	proxy, err := (&ProxyTransport{}).newServer(ctx, remote)
	if err != nil {
		t.Fatal(err)
	}
	local := connectTestServer(t, ctx, proxy)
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
	result, err := local.CallTool(ctx, &mcpInfraUsecases.CallToolParams{Name: "echo", Arguments: map[string]any{"text": "hello"}})
	if err != nil {
		t.Fatal(err)
	}
	text, ok := result.Content[0].(*mcpInfraUsecases.TextContent)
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
