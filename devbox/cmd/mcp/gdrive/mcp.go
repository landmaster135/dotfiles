package gdrive

import (
	"context"
	"fmt"
	"os"

	"github.com/landmaster135/devbox/internal/gdrive/usecases"
	mcpinfra "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var mcpInfra = mcpinfra.NewService(nil).Official()

func createGoogleDriveServer(service *usecases.Service) (*mcp.Server, error) {
	s := mcpInfra.NewServer("Google Drive API Server", "0.1.0")
	if err := setGoogleDriveServer(service, s); err != nil {
		return nil, err
	}
	mcpInfra.AddPrompt(s, &mcp.Prompt{Name: "system_prompt_01", Description: "This is a prompt for the Google Drive client."}, func(context.Context, *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		return &mcp.GetPromptResult{Description: "System prompt for the Google Drive client.", Messages: []*mcp.PromptMessage{{Role: mcpinfra.RoleAssistant, Content: &mcp.TextContent{Text: "You use this great client for Google Drive well."}}}}, nil
	})
	return s, nil
}

func BuildGoogleDriveServer() {
	credentials := os.Getenv("GDRIVE_CREDENTIALS_PATH")
	if credentials == "" {
		credentials = ".gdrive-server-credentials.json"
	}
	service := usecases.NewService(nil, nil)
	err := service.Connect(context.Background(), credentials, "token.json")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Google Drive initialization: %v\n", err)
		os.Exit(1)
	}
	s, err := createGoogleDriveServer(service)
	if err == nil {
		err = mcpInfra.Run(context.Background(), s)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
