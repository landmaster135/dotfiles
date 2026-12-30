// Package config exposes the MCP protocol types used by the official adapter.
package config

import "github.com/modelcontextprotocol/go-sdk/mcp"

type Server = mcp.Server
type Client = mcp.Client
type ClientSession = mcp.ClientSession
type Transport = mcp.Transport
type Tool = mcp.Tool
type ToolAnnotations = mcp.ToolAnnotations
type ToolHandler = mcp.ToolHandler
type CallToolRequest = mcp.CallToolRequest
type CallToolResult = mcp.CallToolResult
type CallToolParamsRaw = mcp.CallToolParamsRaw
type CallToolParams = mcp.CallToolParams
type Content = mcp.Content
type TextContent = mcp.TextContent
type Prompt = mcp.Prompt
type PromptHandler = mcp.PromptHandler
type GetPromptRequest = mcp.GetPromptRequest
type GetPromptResult = mcp.GetPromptResult
type PromptMessage = mcp.PromptMessage
type Role = mcp.Role
type Resource = mcp.Resource
type ResourceTemplate = mcp.ResourceTemplate
type ResourceHandler = mcp.ResourceHandler
type ResourceContents = mcp.ResourceContents
type ReadResourceRequest = mcp.ReadResourceRequest
type ReadResourceParams = mcp.ReadResourceParams
type ReadResourceResult = mcp.ReadResourceResult

const RoleAssistant Role = "assistant"
