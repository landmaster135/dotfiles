package usecases

import (
	"github.com/landmaster135/devbox/internal/mcp_infra_official/config"
	"github.com/landmaster135/devbox/internal/mcp_infra_official/infrastructures"
)

type Server = config.Server
type Client = config.Client
type ClientSession = config.ClientSession
type Transport = config.Transport
type Tool = config.Tool
type ToolAnnotations = config.ToolAnnotations
type ToolHandler = config.ToolHandler
type CallToolRequest = config.CallToolRequest
type CallToolResult = config.CallToolResult
type CallToolParamsRaw = config.CallToolParamsRaw
type CallToolParams = config.CallToolParams
type Content = config.Content
type TextContent = config.TextContent
type Prompt = config.Prompt
type GetPromptRequest = config.GetPromptRequest
type GetPromptResult = config.GetPromptResult
type PromptMessage = config.PromptMessage
type Role = config.Role
type Resource = config.Resource
type ResourceTemplate = config.ResourceTemplate
type ResourceHandler = config.ResourceHandler
type ResourceContents = config.ResourceContents
type ReadResourceRequest = config.ReadResourceRequest
type ReadResourceParams = config.ReadResourceParams
type ReadResourceResult = config.ReadResourceResult
type Property = infrastructures.Property

const RoleAssistant = config.RoleAssistant

type Service struct{ adapter infrastructures.Adapter }

func NewService(adapter infrastructures.Adapter) *Service {
	if adapter == nil {
		adapter = infrastructures.NewAdapter()
	}
	return &Service{adapter: adapter}
}

func (s *Service) Adapter() infrastructures.Adapter { return s.adapter }
