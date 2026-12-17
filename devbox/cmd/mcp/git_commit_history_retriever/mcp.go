package git_commit_history_retriever

import (
	"context"
	"fmt"

	"github.com/landmaster135/devbox/internal/git_commit_history_retriever/config"
	"github.com/landmaster135/devbox/internal/git_commit_history_retriever/usecases"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Mark3labs()

func addPromptIntoServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	prompt := mcpInfra.NewPrompt("git_commit_history_prompt",
		mcpInfra.WithPromptDescription("This is a prompt for the Git commit history retriever."),
	)
	mcpInfra.AddPrompt(s, prompt, func(ctx context.Context, request mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for the Git commit history retriever.",
			Messages: []mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: mcpInfra.NewTextContent("You use this great Git commit history retriever well."),
				},
			},
		}, nil
	})
	return s
}

func handleGetCommitHistory(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	cfg, err := createConfigFromRequest(request)
	if err != nil {
		return nil, err
	}

	// GitCommitHistoryServiceを作成
	service := usecases.NewGitCommitHistoryService(cfg.GitDir, cfg)

	// コミット履歴を取得
	history, err := service.GetCommitHistory()
	if err != nil {
		return nil, fmt.Errorf("gitコミット履歴の取得に失敗しました: %v", err)
	}

	return mcpInfra.NewToolResultText(history), nil
}

func handleGetCommitHistoryWithDetails(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	cfg, err := createConfigFromRequest(request)
	if err != nil {
		return nil, err
	}

	// GitCommitHistoryServiceを作成
	service := usecases.NewGitCommitHistoryService(cfg.GitDir, cfg)

	// コミット履歴と詳細を取得
	historyWithDetails, err := service.GetCommitHistoryWithDetails()
	if err != nil {
		return nil, fmt.Errorf("gitコミット履歴と詳細の取得に失敗しました: %v", err)
	}

	return mcpInfra.NewToolResultText(historyWithDetails), nil
}

// createConfigFromRequest はMCPリクエストからConfigを作成する
func createConfigFromRequest(request mcpInfraUsecases.CallToolRequest) (*config.Config, error) {
	gitDir, err := request.RequireString("git_dir")
	if err != nil {
		return nil, err
	}

	keyword := request.GetString("keyword", "")
	since := request.GetString("since", "")
	until := request.GetString("until", "")

	c, err := config.NewConfig(gitDir, keyword, since, until)
	if err != nil {
		return nil, fmt.Errorf("MCPリクエストからConfigを作成するのに失敗しました: %v", err)
	}
	return c, nil
}

func BuildMcpServer() {
	s := mcpInfra.NewMCPServer(
		"Git Commit History Retriever",
		"1.0.0",
		mcpInfra.WithResourceCapabilities(true, true),
		mcpInfra.WithPromptCapabilities(true),
		mcpInfra.WithLogging(),
	)

	// get_git_commit_history ツール
	historyTool := mcpInfra.NewTool("get_git_commit_history",
		mcpInfra.WithDescription("Get Git commit history from the specified directory"),
		mcpInfra.WithString("git_dir",
			mcpInfra.Required(),
			mcpInfra.Description("Absolute path to the target Git directory"),
		),
		mcpInfra.WithString("keyword",
			mcpInfra.Description("Search keyword (optional)"),
		),
		mcpInfra.WithString("since",
			mcpInfra.Description("Start date (optional, YYYY-MM-DD format)"),
		),
		mcpInfra.WithString("until",
			mcpInfra.Description("End date (optional, YYYY-MM-DD format)"),
		),
	)
	mcpInfra.AddTool(s, historyTool, handleGetCommitHistory)

	// get_git_commit_history_with_details ツール
	detailsTool := mcpInfra.NewTool("get_git_commit_history_with_details",
		mcpInfra.WithDescription("Get Git commit history with detailed information from the specified directory"),
		mcpInfra.WithString("git_dir",
			mcpInfra.Required(),
			mcpInfra.Description("Absolute path to the target Git directory"),
		),
		mcpInfra.WithString("keyword",
			mcpInfra.Description("Search keyword (optional)"),
		),
		mcpInfra.WithString("since",
			mcpInfra.Description("Start date (optional, YYYY-MM-DD format)"),
		),
		mcpInfra.WithString("until",
			mcpInfra.Description("End date (optional, YYYY-MM-DD format)"),
		),
	)
	mcpInfra.AddTool(s, detailsTool, handleGetCommitHistoryWithDetails)

	// プロンプト
	s = addPromptIntoServer(s)

	if err := mcpInfra.ServeStdio(s); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
