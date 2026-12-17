package github

import (
	"context"
	"fmt"
	"os"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Mark3labs()

func addPromptIntoServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	prompt := mcpInfra.NewPrompt("system_prompt_01",
		mcpInfra.WithPromptDescription("This is a prompt for the GitHub client."),
	)
	mcpInfra.AddPrompt(s, prompt, func(ctx context.Context, request mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for the GitHub client.",
			Messages: []mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: mcpInfra.NewTextContent("You use this great GitHub client well."),
				},
			},
		}, nil
	})
	return s
}

func createGitHubServer() *mcpInfraUsecases.MCPServer {
	// 環境変数からGitHubトークンを取得
	token := os.Getenv("GITHUB_PERSONAL_ACCESS_TOKEN")
	if token == "" {
		fmt.Println("Warning: GITHUB_PERSONAL_ACCESS_TOKEN environment variable not set. API rate limits will be restricted.")
	}

	// MCPサーバーを作成
	s := mcpInfra.NewMCPServer(
		"GitHub API Server",
		"1.0.0",
		mcpInfra.WithResourceCapabilities(true, true),
		mcpInfra.WithPromptCapabilities(true),
		mcpInfra.WithLogging(),
	)
	s = setGitHubIssueServer(token, s)
	s = setGitHubPullRequestServer(token, s)
	s = setGitHubRepositoryServer(token, s)
	s = setGitHubGlobalServer(token, s)

	// プロンプト
	s = addPromptIntoServer(s)

	return s
}

// BuildGitHubServer はGitHubのMCPサーバーを構築します
func BuildGitHubServer() {
	s := createGitHubServer()

	// サーバーを起動
	if err := mcpInfra.ServeStdio(s); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
