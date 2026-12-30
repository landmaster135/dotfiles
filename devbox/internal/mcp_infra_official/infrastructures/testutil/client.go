// Package testutil provides an in-memory MCP client for server integration tests.
package testutil

import (
	"context"
	"testing"

	"github.com/landmaster135/devbox/internal/mcp_infra_official/config"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Connect starts an in-memory client and registers cleanup for both sessions.
func Connect(t testing.TB, ctx context.Context, server *config.Server) *mcp.ClientSession {
	t.Helper()
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = serverSession.Close() })

	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	clientSession, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = clientSession.Close() })
	return clientSession
}
