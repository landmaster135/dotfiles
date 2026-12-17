package everart

import (
	"context"
	"fmt"
	"os"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Mark3labs()

func createEverArtServer() *mcpInfraUsecases.MCPServer {
	// 環境変数からEverArt APIキーを取得
	apiKey := os.Getenv("EVERART_API_KEY")
	if apiKey == "" {
		fmt.Println("Warning: EVERART_API_KEY environment variable not set. API will not function correctly.")
	}

	// MCPサーバーを作成
	s := mcpInfra.NewMCPServer(
		"EverArt API Server",
		version,
		mcpInfra.WithResourceCapabilities(true, true),
		mcpInfra.WithPromptCapabilities(true),
		mcpInfra.WithLogging(),
	)
	s = SetEverArtImageServer(apiKey, s)

	return s
}

func addPromptIntoServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	prompt := mcpInfra.NewPrompt("system_prompt_01",
		mcpInfra.WithPromptDescription("This is a prompt for the EverArt client."),
	)
	mcpInfra.AddPrompt(s, prompt, func(ctx context.Context, request mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for the EverArt client.",
			Messages: []mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: mcpInfra.NewTextContent("You use this great client for EverArt well."),
				},
			},
		}, nil
	})
	return s
}

// BuildEverArtServer はEverArtのMCPサーバーを構築します
func BuildEverArtServer() {
	s := createEverArtServer()

	// プロンプト
	s = addPromptIntoServer(s)

	// サーバーを起動
	if err := mcpInfra.ServeStdio(s); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
