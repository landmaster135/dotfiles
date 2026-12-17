package mark3labs

import (
	"github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/config"
	mcp "github.com/mark3labs/mcp-go/mcp"
	server "github.com/mark3labs/mcp-go/server"
)

type Adapter interface {
	NewToolResultText(text string) *config.CallToolResult
	FormatNumberResult(value float64) *config.CallToolResult
	NewTextContent(text string) config.TextContent
	NewPrompt(name string, opts ...config.PromptOption) config.Prompt
	WithPromptDescription(description string) config.PromptOption

	NewTool(name string, opts ...config.ToolOption) config.Tool
	WithDescription(description string) config.ToolOption
	WithString(name string, opts ...config.PropertyOption) config.ToolOption
	WithNumber(name string, opts ...config.PropertyOption) config.ToolOption
	WithArray(name string, opts ...config.PropertyOption) config.ToolOption
	WithBoolean(name string, opts ...config.PropertyOption) config.ToolOption
	WithObject(name string, opts ...config.PropertyOption) config.ToolOption
	WithReadOnlyHintAnnotation(value bool) config.ToolOption
	WithIdempotentHintAnnotation(value bool) config.ToolOption
	Required() config.PropertyOption
	Description(description string) config.PropertyOption
	Enum(values ...string) config.PropertyOption
	Min(min float64) config.PropertyOption
	Pattern(pattern string) config.PropertyOption
	Items(schema any) config.PropertyOption

	NewResource(uri, name string, opts ...config.ResourceOption) config.Resource
	WithResourceDescription(description string) config.ResourceOption
	WithMIMEType(mimeType string) config.ResourceOption
	AddResource(s *config.MCPServer, resource config.Resource, handler config.ResourceHandlerFunc) *config.MCPServer

	NewMCPServer(name, version string, opts ...config.ServerOption) *config.MCPServer
	WithResourceCapabilities(subscribe, listChanged bool) config.ServerOption
	WithPromptCapabilities(listChanged bool) config.ServerOption
	WithLogging() config.ServerOption

	AddPrompt(
		s *config.MCPServer,
		prompt config.Prompt,
		handler config.PromptHandlerFunc,
	) *config.MCPServer
	AddTool(
		s *config.MCPServer,
		tool config.Tool,
		handler config.ToolHandlerFunc,
	) *config.MCPServer

	ServeStdio(s *config.MCPServer) error
}

type Mark3labsAdapter struct {
	serveStdioFunc func(s *config.MCPServer) error
}

var _ Adapter = (*Mark3labsAdapter)(nil)

func NewAdapter() Adapter {
	return NewAdapterWithServeStdioFunc(nil)
}

func NewAdapterWithServeStdioFunc(serveStdioFunc func(s *config.MCPServer) error) Adapter {
	stdioFunc := serveStdioFunc
	if stdioFunc == nil {
		stdioFunc = func(s *config.MCPServer) error {
			return server.ServeStdio(s)
		}
	}

	return &Mark3labsAdapter{
		serveStdioFunc: stdioFunc,
	}
}

func (a *Mark3labsAdapter) NewToolResultText(text string) *config.CallToolResult {
	return mcp.NewToolResultText(text)
}

func (a *Mark3labsAdapter) FormatNumberResult(value float64) *config.CallToolResult {
	return mcp.FormatNumberResult(value)
}

func (a *Mark3labsAdapter) NewTextContent(text string) config.TextContent {
	return mcp.NewTextContent(text)
}

func (a *Mark3labsAdapter) NewPrompt(name string, opts ...config.PromptOption) config.Prompt {
	return mcp.NewPrompt(name, opts...)
}

func (a *Mark3labsAdapter) WithPromptDescription(description string) config.PromptOption {
	return mcp.WithPromptDescription(description)
}

func (a *Mark3labsAdapter) NewTool(name string, opts ...config.ToolOption) config.Tool {
	return mcp.NewTool(name, opts...)
}

func (a *Mark3labsAdapter) WithDescription(description string) config.ToolOption {
	return mcp.WithDescription(description)
}

func (a *Mark3labsAdapter) WithString(name string, opts ...config.PropertyOption) config.ToolOption {
	return mcp.WithString(name, opts...)
}

func (a *Mark3labsAdapter) WithNumber(name string, opts ...config.PropertyOption) config.ToolOption {
	return mcp.WithNumber(name, opts...)
}

func (a *Mark3labsAdapter) WithArray(name string, opts ...config.PropertyOption) config.ToolOption {
	return mcp.WithArray(name, opts...)
}

func (a *Mark3labsAdapter) WithBoolean(name string, opts ...config.PropertyOption) config.ToolOption {
	return mcp.WithBoolean(name, opts...)
}

func (a *Mark3labsAdapter) WithObject(name string, opts ...config.PropertyOption) config.ToolOption {
	return mcp.WithObject(name, opts...)
}

func (a *Mark3labsAdapter) WithReadOnlyHintAnnotation(value bool) config.ToolOption {
	return mcp.WithReadOnlyHintAnnotation(value)
}

func (a *Mark3labsAdapter) WithIdempotentHintAnnotation(value bool) config.ToolOption {
	return mcp.WithIdempotentHintAnnotation(value)
}

func (a *Mark3labsAdapter) Required() config.PropertyOption {
	return mcp.Required()
}

func (a *Mark3labsAdapter) Description(description string) config.PropertyOption {
	return mcp.Description(description)
}

func (a *Mark3labsAdapter) Enum(values ...string) config.PropertyOption {
	return mcp.Enum(values...)
}

func (a *Mark3labsAdapter) Min(min float64) config.PropertyOption {
	return mcp.Min(min)
}

func (a *Mark3labsAdapter) Pattern(pattern string) config.PropertyOption {
	return mcp.Pattern(pattern)
}

func (a *Mark3labsAdapter) Items(schema any) config.PropertyOption {
	return mcp.Items(schema)
}

func (a *Mark3labsAdapter) NewResource(uri, name string, opts ...config.ResourceOption) config.Resource {
	return mcp.NewResource(uri, name, opts...)
}

func (a *Mark3labsAdapter) WithResourceDescription(description string) config.ResourceOption {
	return mcp.WithResourceDescription(description)
}

func (a *Mark3labsAdapter) WithMIMEType(mimeType string) config.ResourceOption {
	return mcp.WithMIMEType(mimeType)
}

func (a *Mark3labsAdapter) AddResource(s *config.MCPServer, resource config.Resource, handler config.ResourceHandlerFunc) *config.MCPServer {
	s.AddResource(resource, handler)
	return s
}

func (a *Mark3labsAdapter) NewMCPServer(
	name,
	version string,
	opts ...config.ServerOption,
) *config.MCPServer {
	return server.NewMCPServer(name, version, opts...)
}

func (a *Mark3labsAdapter) WithResourceCapabilities(
	subscribe,
	listChanged bool,
) config.ServerOption {
	return server.WithResourceCapabilities(subscribe, listChanged)
}

func (a *Mark3labsAdapter) WithPromptCapabilities(listChanged bool) config.ServerOption {
	return server.WithPromptCapabilities(listChanged)
}

func (a *Mark3labsAdapter) WithLogging() config.ServerOption {
	return server.WithLogging()
}

func (a *Mark3labsAdapter) AddPrompt(
	s *config.MCPServer,
	prompt config.Prompt,
	handler config.PromptHandlerFunc,
) *config.MCPServer {
	s.AddPrompt(prompt, handler)
	return s
}

func (a *Mark3labsAdapter) AddTool(
	s *config.MCPServer,
	tool config.Tool,
	handler config.ToolHandlerFunc,
) *config.MCPServer {
	s.AddTool(tool, handler)
	return s
}

func (a *Mark3labsAdapter) ServeStdio(s *config.MCPServer) error {
	return a.serveStdioFunc(s)
}
