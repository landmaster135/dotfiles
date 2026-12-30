package infrastructures

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/landmaster135/devbox/internal/mcp_infra_official/config"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Adapter owns protocol operations, keeping server setup and validation testable.
type Adapter interface {
	NewServer(name, version string) *config.Server
	NewClient(name, version string) *config.Client
	NewStreamableHTTPTransport(endpoint string, client *http.Client) config.Transport
	NewSSETransport(endpoint string, client *http.Client) config.Transport
	NewInMemoryTransports() (config.Transport, config.Transport)
	NewSSEHandler(server *config.Server) http.Handler
	NewStreamableHTTPHandler(server *config.Server) http.Handler
	NewTool(name, description string, properties ...Property) *config.Tool
	AddTool(*config.Server, *config.Tool, config.ToolHandler) error
	AddRawTool(*config.Server, *config.Tool, config.ToolHandler) error
	AddPrompt(*config.Server, *config.Prompt, config.PromptHandler)
	AddResource(*config.Server, *config.Resource, config.ResourceHandler)
	AddResourceTemplate(*config.Server, *config.ResourceTemplate, config.ResourceHandler)
	Run(context.Context, *config.Server) error
}

type SDKAdapter struct{}

func (*SDKAdapter) NewTool(name, description string, properties ...Property) *config.Tool {
	return NewTool(name, description, properties...)
}

func NewAdapter() Adapter { return &SDKAdapter{} }

func (*SDKAdapter) NewServer(name, version string) *config.Server {
	return mcp.NewServer(&mcp.Implementation{Name: name, Version: version}, nil)
}

func (*SDKAdapter) NewClient(name, version string) *config.Client {
	return mcp.NewClient(&mcp.Implementation{Name: name, Version: version}, nil)
}

func (*SDKAdapter) NewStreamableHTTPTransport(endpoint string, client *http.Client) config.Transport {
	return &mcp.StreamableClientTransport{Endpoint: endpoint, HTTPClient: client, MaxRetries: -1}
}

func (*SDKAdapter) NewSSETransport(endpoint string, client *http.Client) config.Transport {
	return &mcp.SSEClientTransport{Endpoint: endpoint, HTTPClient: client}
}

func (*SDKAdapter) NewInMemoryTransports() (config.Transport, config.Transport) {
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	return serverTransport, clientTransport
}

func (*SDKAdapter) NewSSEHandler(server *config.Server) http.Handler {
	return mcp.NewSSEHandler(func(*http.Request) *mcp.Server { return server }, nil)
}

func (*SDKAdapter) NewStreamableHTTPHandler(server *config.Server) http.Handler {
	return mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, nil)
}

func validateTool(tool *config.Tool) error {
	if tool == nil || tool.Name == "" || tool.InputSchema == nil {
		return fmt.Errorf("tool requires a name and input schema")
	}
	encoded, err := json.Marshal(tool.InputSchema)
	if err != nil {
		return fmt.Errorf("encode input schema: %w", err)
	}
	var shape struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(encoded, &shape); err != nil || shape.Type != "object" {
		return fmt.Errorf("tool input schema must be an object schema")
	}
	return nil
}

// AddTool validates arguments against the tool schema before invoking handler.
func (a *SDKAdapter) AddTool(server *config.Server, tool *config.Tool, handler config.ToolHandler) error {
	if server == nil || handler == nil {
		return fmt.Errorf("server and handler are required")
	}
	if err := validateTool(tool); err != nil {
		return err
	}
	encoded, err := json.Marshal(tool.InputSchema)
	if err != nil {
		return err
	}
	var schema jsonschema.Schema
	if err := json.Unmarshal(encoded, &schema); err != nil {
		return fmt.Errorf("decode schema: %w", err)
	}
	resolved, err := schema.Resolve(nil)
	if err != nil {
		return fmt.Errorf("resolve schema: %w", err)
	}
	var schemaShape struct {
		Properties map[string]struct {
			Type string `json:"type"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(encoded, &schemaShape); err != nil {
		return fmt.Errorf("decode schema properties: %w", err)
	}
	return a.AddRawTool(server, tool, func(ctx context.Context, req *config.CallToolRequest) (*config.CallToolResult, error) {
		if req.Params == nil {
			return nil, fmt.Errorf("missing tool parameters")
		}
		if len(req.Params.Arguments) == 0 {
			requestCopy, paramsCopy := *req, *req.Params
			paramsCopy.Arguments = json.RawMessage(`{}`)
			requestCopy.Params = &paramsCopy
			req = &requestCopy
		}
		var args any
		if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
			return nil, fmt.Errorf("decode arguments: %w", err)
		}
		if err := resolved.Validate(args); err != nil {
			return nil, fmt.Errorf("invalid arguments: %w", err)
		}
		var rawArgs map[string]json.RawMessage
		if err := json.Unmarshal(req.Params.Arguments, &rawArgs); err != nil {
			return nil, err
		}
		changed := false
		for name, property := range schemaShape.Properties {
			if property.Type != "integer" {
				continue
			}
			raw, ok := rawArgs[name]
			if !ok {
				continue
			}
			n, err := strconv.ParseFloat(string(raw), 64)
			max := float64(9007199254740991)
			min := -max
			if strconv.IntSize == 32 {
				max = 2147483647
				min = -2147483648
			}
			if err != nil || math.IsInf(n, 0) || math.IsNaN(n) || math.Trunc(n) != n || n < min || n > max {
				return nil, fmt.Errorf("invalid integer argument %s", name)
			}
			rawArgs[name] = json.RawMessage(strconv.FormatInt(int64(n), 10))
			changed = true
		}
		if changed {
			normalized, err := json.Marshal(rawArgs)
			if err != nil {
				return nil, err
			}
			requestCopy, paramsCopy := *req, *req.Params
			paramsCopy.Arguments = normalized
			requestCopy.Params = &paramsCopy
			req = &requestCopy
		}
		result, err := handler(ctx, req)
		if err != nil {
			return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}, nil
		}
		return result, nil
	})
}

// AddRawTool delegates validation to an upstream server, for use by proxies.
func (*SDKAdapter) AddRawTool(server *config.Server, tool *config.Tool, handler config.ToolHandler) error {
	if server == nil || handler == nil {
		return fmt.Errorf("server and handler are required")
	}
	if err := validateTool(tool); err != nil {
		return err
	}
	server.AddTool(tool, handler)
	return nil
}

func (*SDKAdapter) AddPrompt(server *config.Server, prompt *config.Prompt, handler config.PromptHandler) {
	server.AddPrompt(prompt, handler)
}
func (*SDKAdapter) AddResource(server *config.Server, resource *config.Resource, handler config.ResourceHandler) {
	server.AddResource(resource, handler)
}
func (*SDKAdapter) AddResourceTemplate(server *config.Server, resource *config.ResourceTemplate, handler config.ResourceHandler) {
	server.AddResourceTemplate(resource, handler)
}
func (*SDKAdapter) Run(ctx context.Context, server *config.Server) error {
	return server.Run(ctx, &mcp.StdioTransport{})
}
