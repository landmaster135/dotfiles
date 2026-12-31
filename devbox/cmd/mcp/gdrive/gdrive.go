package gdrive

import (
	"context"
	"encoding/json"

	"github.com/landmaster135/devbox/internal/gdrive/usecases"
	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
)

func handleSearch(service *usecases.Service) mcpInfraUsecases.ToolHandler {
	return func(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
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
		return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: result}}}, nil
	}
}

func handleReadResource(service *usecases.Service) mcpInfraUsecases.ResourceHandler {
	return func(ctx context.Context, request *mcpInfraUsecases.ReadResourceRequest) (*mcpInfraUsecases.ReadResourceResult, error) {
		result, err := service.ReadResource(ctx, request.Params.URI)
		if err != nil {
			return nil, err
		}
		return &mcpInfraUsecases.ReadResourceResult{Contents: []*mcpInfraUsecases.ResourceContents{{
			URI: result.URI, MIMEType: result.MIMEType, Text: result.Text, Blob: result.Blob,
		}}}, nil
	}
}

func setGoogleDriveServer(service *usecases.Service, server *mcpInfraUsecases.Server) error {
	tool := mcpInfra.NewTool(
		"search",
		"Search for files in Google Drive",
		mcpInfraUsecases.Property{
			Name:        "query",
			Type:        "string",
			Required:    true,
			Description: "Search query",
		},
	)
	if err := mcpInfra.AddTool(server, tool, handleSearch(service)); err != nil {
		return err
	}
	mcpInfra.AddResource(server, &mcpInfraUsecases.Resource{
		URI:         "gdrive:///",
		Name:        "Google Drive",
		Description: "Google Drive root directory",
		MIMEType:    "text/plain",
	}, func(context.Context, *mcpInfraUsecases.ReadResourceRequest) (*mcpInfraUsecases.ReadResourceResult, error) {
		return &mcpInfraUsecases.ReadResourceResult{
			Contents: []*mcpInfraUsecases.ResourceContents{{URI: "gdrive:///", MIMEType: "text/plain", Text: "Google Drive"}},
		}, nil
	})
	mcpInfra.AddResourceTemplate(server, &mcpInfraUsecases.ResourceTemplate{
		URITemplate: "gdrive:///{fileID}",
		Name:        "Google Drive file",
		Description: "Read a Google Drive file",
	}, handleReadResource(service))
	return nil
}
