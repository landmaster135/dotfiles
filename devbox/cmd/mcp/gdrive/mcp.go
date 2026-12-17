package gdrive

import (
	"context"
	"fmt"
	"os"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Mark3labs()

// バージョン情報
const version = "0.1.0"

func addPromptIntoServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	prompt := mcpInfra.NewPrompt("system_prompt_01",
		mcpInfra.WithPromptDescription("This is a prompt for the Google Drive client."),
	)
	mcpInfra.AddPrompt(s, prompt, func(ctx context.Context, request mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for the Google Drive client.",
			Messages: []mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: mcpInfra.NewTextContent("You use this great client for Google Drive well."),
				},
			},
		}, nil
	})
	return s
}

// createGoogleDriveServer はGoogleドライブのMCPサーバーを作成します
func createGoogleDriveServer() *mcpInfraUsecases.MCPServer {
	// 環境変数から認証情報のパスを取得
	credentialsPath := os.Getenv("GDRIVE_CREDENTIALS_PATH")
	if credentialsPath == "" {
		fmt.Fprintln(os.Stderr, "Warning: GDRIVE_CREDENTIALS_PATH environment variable not set. Using default path.")
		credentialsPath = ".gdrive-server-credentials.json"
	}

	// MCPサーバーを作成
	s := mcpInfra.NewMCPServer(
		"Google Drive API Server",
		version,
		mcpInfra.WithResourceCapabilities(true, true),
		mcpInfra.WithPromptCapabilities(true),
		mcpInfra.WithLogging(),
	)

	// Googleドライブ機能を設定
	s = SetGoogleDriveServer(credentialsPath, s)

	// プロンプト
	s = addPromptIntoServer(s)

	return s
}

// BuildGoogleDriveServer はGoogleドライブのMCPサーバーを構築します
func BuildGoogleDriveServer() {
	s := createGoogleDriveServer()

	// サーバーを起動
	if err := mcpInfra.ServeStdio(s); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
	}
}
