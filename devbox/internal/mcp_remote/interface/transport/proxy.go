package transport

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
	"github.com/landmaster135/devbox/internal/mcp_remote/config"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ProxyTransport connects a local stdio server to a remote MCP client session.
type ProxyTransport struct {
	config           *config.Config
	cancel           context.CancelFunc
	connectionCancel context.CancelFunc
	connectTimeout   time.Duration
	session          *mcp.ClientSession
	done             chan error
	once             sync.Once
}

func NewProxyTransport(cfg *config.Config) *ProxyTransport {
	return &ProxyTransport{config: cfg}
}

// headerTransport only sends configured headers to the configured origin.
type headerTransport struct {
	mu      sync.RWMutex
	base    http.RoundTripper
	origin  *url.URL
	headers map[string]string
}

func (t *headerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	copyReq := req.Clone(req.Context())
	copyReq.Header = req.Header.Clone()
	if req.URL.Scheme == t.origin.Scheme && req.URL.Host == t.origin.Host {
		for k, v := range t.headers {
			copyReq.Header.Set(k, v)
		}
	} else {
		for k := range t.headers {
			copyReq.Header.Del(k)
		}
	}
	t.mu.RLock()
	base := t.base
	t.mu.RUnlock()
	return base.RoundTrip(copyReq)
}

func (t *headerTransport) setBase(base http.RoundTripper) { t.mu.Lock(); t.base = base; t.mu.Unlock() }

func (p *ProxyTransport) connect(ctx context.Context) (*mcp.ClientSession, error) {
	origin, err := url.Parse(p.config.ServerURL)
	if err != nil {
		return nil, err
	}
	timeout := p.connectTimeout
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	base := http.DefaultTransport.(*http.Transport).Clone()
	connectBase := base.Clone()
	connectBase.ResponseHeaderTimeout = timeout
	headers := &headerTransport{base: connectBase, origin: origin, headers: p.config.Headers}
	httpClient := &http.Client{Transport: headers}
	client := mcp.NewClient(&mcp.Implementation{Name: "mcp-remote", Version: "1.0.0"}, nil)
	var transports []mcp.Transport
	httpTransport := &mcp.StreamableClientTransport{Endpoint: origin.String(), HTTPClient: httpClient, MaxRetries: -1}
	sseTransport := &mcp.SSEClientTransport{Endpoint: origin.String(), HTTPClient: httpClient}
	switch p.config.TransportStrategy {
	case config.TransportHTTPOnly:
		transports = []mcp.Transport{httpTransport}
	case config.TransportSSEOnly:
		transports = []mcp.Transport{sseTransport}
	case config.TransportHTTPFirst:
		transports = []mcp.Transport{httpTransport, sseTransport}
	case config.TransportSSEFirst:
		transports = []mcp.Transport{sseTransport, httpTransport}
	default:
		return nil, fmt.Errorf("unsupported transport: %s", p.config.TransportStrategy)
	}
	var lastErr error
	for _, transport := range transports {
		attemptCtx, cancel := context.WithCancel(ctx)
		timer := time.AfterFunc(timeout, cancel)
		session, err := client.Connect(attemptCtx, transport, nil)
		timer.Stop()
		if err == nil {
			p.connectionCancel = cancel
			headers.setBase(base)
			return session, nil
		}
		cancel()
		lastErr = err
		if ctx.Err() != nil {
			break
		}
	}
	return nil, fmt.Errorf("remote MCP connection failed: %w", lastErr)
}

// Start connects upstream and registers its tools before accepting stdio clients.
func (p *ProxyTransport) Start(parent context.Context) error {
	ctx, cancel := context.WithCancel(parent)
	p.cancel = cancel
	session, err := p.connect(ctx)
	if err != nil {
		cancel()
		return err
	}
	p.session = session
	server, err := p.newServer(ctx, session)
	if err != nil {
		session.Close()
		cancel()
		return err
	}
	p.done = make(chan error, 1)
	go func() { p.done <- server.Run(ctx, &mcp.StdioTransport{}) }()
	return nil
}

func (p *ProxyTransport) newServer(ctx context.Context, session *mcp.ClientSession) (*mcp.Server, error) {
	adapter := mcpInfraUsecases.NewService(nil).Official()
	server := adapter.NewServer("MCP Remote Proxy", "1.0.0")
	names := make(map[string]bool)
	for tool, err := range session.Tools(ctx, nil) {
		if err != nil {
			return nil, fmt.Errorf("list tools: %w", err)
		}
		if tool == nil || tool.Name == "" || tool.InputSchema == nil || names[tool.Name] {
			return nil, fmt.Errorf("invalid or duplicate remote tool")
		}
		names[tool.Name] = true
		name := tool.Name
		if err := adapter.AddRawTool(server, tool, func(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: request.Params.Arguments})
		}); err != nil {
			return nil, fmt.Errorf("register tool %q: %w", name, err)
		}
	}
	return server, nil
}

func (p *ProxyTransport) Stop() error {
	var err error
	p.once.Do(func() {
		if p.cancel != nil {
			p.cancel()
		}
		if p.connectionCancel != nil {
			p.connectionCancel()
		}
		if p.session != nil {
			err = p.session.Close()
		}
	})
	return err
}

func (p *ProxyTransport) Wait() error { return <-p.done }
