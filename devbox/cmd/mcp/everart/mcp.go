package everart

import (
	"context"
	"fmt"
	"os"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Official()

func createEverArtServer() (*mcpInfraUsecases.Server, error) {
	apiKey := os.Getenv("EVERART_API_KEY")
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "Warning: EVERART_API_KEY environment variable not set. API will not function correctly.")
	}
	s := mcpInfra.NewServer("EverArt API Server", version)
	if err := SetEverArtImageServer(apiKey, s); err != nil {
		return nil, err
	}
	mcpInfra.AddPrompt(s, &mcpInfraUsecases.Prompt{
		Name:        "system_prompt_01",
		Description: "This is a prompt for the EverArt client.",
	}, func(context.Context, *mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for the EverArt client.",
			Messages: []*mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: &mcpInfraUsecases.TextContent{Text: "You use this great client for EverArt well."},
				},
			},
		}, nil
	})
	return s, nil
}

func BuildEverArtServer() {
	s, err := createEverArtServer()
	if err == nil {
		err = mcpInfra.Run(context.Background(), s)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
