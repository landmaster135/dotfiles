package gdrive

import (
	"context"
	"encoding/json"

	"github.com/landmaster135/devbox/internal/gdrive/usecases"
	"github.com/landmaster135/devbox/internal/mcp_infra_official/infrastructures/official"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func handleSearch(service *usecases.Service) mcp.ToolHandler {
	return func(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args struct {
			Query string `json:"query"`
		}
		if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
			return nil, err
		}
		result, err := service.Search(ctx, args.Query)
		if err != nil {
			return nil, err
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: result}}}, nil
	}
}

func handleReadResource(service *usecases.Service) mcp.ResourceHandler {
	return func(ctx context.Context, request *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		result, err := service.ReadResource(ctx, request.Params.URI)
		if err != nil {
			return nil, err
		}
		return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{
			URI: result.URI, MIMEType: result.MIMEType, Text: result.Text, Blob: result.Blob,
		}}}, nil
	}
}

func setGoogleDriveServer(service *usecases.Service, server *mcp.Server) error {
	tool := official.NewTool("search", "Search for files in Google Drive", official.Property{Name: "query", Type: "string", Required: true, Description: "Search query"})
	if err := mcpInfra.AddTool(server, tool, handleSearch(service)); err != nil {
		return err
	}
	mcpInfra.AddResource(server, &mcp.Resource{URI: "gdrive:///", Name: "Google Drive", Description: "Google Drive root directory", MIMEType: "text/plain"}, func(context.Context, *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: "gdrive:///", MIMEType: "text/plain", Text: "Google Drive"}}}, nil
	})
	mcpInfra.AddResourceTemplate(server, &mcp.ResourceTemplate{URITemplate: "gdrive:///{fileID}", Name: "Google Drive file", Description: "Read a Google Drive file"}, handleReadResource(service))
	return nil
}
