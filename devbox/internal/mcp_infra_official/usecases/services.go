package usecases

import (
	"github.com/landmaster135/devbox/internal/mcp_infra_official/config"
	"github.com/landmaster135/devbox/internal/mcp_infra_official/infrastructures/official"
)

type Server = config.Server
type Tool = config.Tool
type CallToolRequest = config.CallToolRequest
type CallToolResult = config.CallToolResult
type CallToolParamsRaw = config.CallToolParamsRaw
type Content = config.Content
type TextContent = config.TextContent
type Prompt = config.Prompt
type GetPromptRequest = config.GetPromptRequest
type GetPromptResult = config.GetPromptResult
type PromptMessage = config.PromptMessage
type Role = config.Role
type Resource = config.Resource
type ResourceTemplate = config.ResourceTemplate
type ResourceContents = config.ResourceContents
type ReadResourceRequest = config.ReadResourceRequest
type ReadResourceResult = config.ReadResourceResult

const RoleAssistant = config.RoleAssistant

type Service struct{ adapter official.Adapter }

func NewService(adapter official.Adapter) *Service {
	if adapter == nil {
		adapter = official.NewAdapter()
	}
	return &Service{adapter: adapter}
}

func (s *Service) Official() official.Adapter { return s.adapter }
