package usecases

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	config "github.com/landmaster135/devbox/internal/mcp_remote/config"
)

type testProxyTransport struct{ started bool }

func (t *testProxyTransport) Start(context.Context) error { t.started = true; return nil }
func (*testProxyTransport) Stop() error                   { return nil }
func (*testProxyTransport) Wait() error                   { return nil }

func TestProxyService_InitializeProxyUsesConfig(t *testing.T) {
	cfg := &config.Config{ServerURL: "https://example.com/mcp"}
	transport := &testProxyTransport{}
	service := NewProxyService()
	service.newTransport = func(got *Config) ProxyTransport {
		assert.Same(t, cfg, got)
		return transport
	}
	assert.NoError(t, service.initializeProxy(context.Background(), cfg))
	assert.True(t, transport.started)
}

// TestProxyService_NewProxyService は新しいProxyServiceの作成をテストする
func TestProxyService_NewProxyService_Normal(t *testing.T) {
	service := NewProxyService()

	assert.NotNil(t, service)
	assert.NotNil(t, service.logger)
}

func TestProxyService_RunProxy_RejectsUnsupportedOAuth(t *testing.T) {
	service := NewProxyService()
	for _, cfg := range []*config.Config{
		{CallbackPort: 3334},
		{StaticOAuthClientInfo: map[string]interface{}{}},
		{AuthorizeResource: "resource"},
	} {
		err := service.RunProxy(cfg)
		assert.ErrorContains(t, err, "OAuth options are not supported")
	}
}

// TestProxyService_validateServerURL はサーバーURL検証をテストする
func TestProxyService_validateServerURL_Normal(t *testing.T) {
	service := NewProxyService()
	cfg := &config.Config{
		ServerURL: "https://example.com/mcp/sse",
		Debug:     false,
	}

	err := service.validateServerURL(cfg)
	assert.NoError(t, err)
}

// TestAuthService_NewAuthService は新しいAuthServiceの作成をテストする
func TestAuthService_NewAuthService_Normal(t *testing.T) {
	service := NewAuthService()

	assert.NotNil(t, service)
	assert.NotNil(t, service.logger)
}

// TestAuthService_InitializeAuth はOAuth認証初期化をテストする
func TestAuthService_InitializeAuth_Normal(t *testing.T) {
	service := NewAuthService()
	cfg := &config.Config{
		ServerURL: "https://example.com/mcp/sse",
		Debug:     false,
	}

	err := service.InitializeAuth(cfg)
	assert.NoError(t, err)
}

// TestTransportService_NewTransportService は新しいTransportServiceの作成をテストする
func TestTransportService_NewTransportService_Normal(t *testing.T) {
	service := NewTransportService()

	assert.NotNil(t, service)
	assert.NotNil(t, service.logger)
}

// TestTransportService_CreateTransport はトランスポート作成をテストする
func TestTransportService_CreateTransport_Normal(t *testing.T) {
	service := NewTransportService()
	cfg := &config.Config{
		ServerURL:         "https://example.com/mcp/sse",
		TransportStrategy: config.TransportHTTPFirst,
		Debug:             false,
	}

	err := service.CreateTransport(cfg)
	assert.NoError(t, err)
}
