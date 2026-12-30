package gdrive

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/landmaster135/devbox/internal/gdrive/usecases"
	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Official()

func createGoogleDriveServer(service *usecases.Service) (*mcpInfraUsecases.Server, error) {
	s := mcpInfra.NewServer("Google Drive API Server", "0.1.0")
	if err := setGoogleDriveServer(service, s); err != nil {
		return nil, err
	}
	mcpInfra.AddPrompt(s, &mcpInfraUsecases.Prompt{
		Name:        "system_prompt_01",
		Description: "This is a prompt for the Google Drive client.",
	}, func(context.Context, *mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for the Google Drive client.",
			Messages: []*mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: &mcpInfraUsecases.TextContent{Text: "You use this great client for Google Drive well."},
				},
			},
		}, nil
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
		if errors.Is(err, usecases.ErrTokenUnavailable) {
			fmt.Fprintf(os.Stderr, "Run go run ./cmd/cli/gdrive-auth -credentials %q before starting the server.\n", credentials)
		}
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
