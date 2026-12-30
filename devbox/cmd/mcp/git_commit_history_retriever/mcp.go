package git_commit_history_retriever

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/landmaster135/devbox/internal/git_commit_history_retriever/config"
	"github.com/landmaster135/devbox/internal/git_commit_history_retriever/usecases"
	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Official()

func addPromptIntoServer(s *mcpInfraUsecases.Server) *mcpInfraUsecases.Server {
	mcpInfra.AddPrompt(s, &mcpInfraUsecases.Prompt{
		Name:        "git_commit_history_prompt",
		Description: "This is a prompt for the Git commit history retriever.",
	}, func(context.Context, *mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for the Git commit history retriever.",
			Messages: []*mcpInfraUsecases.PromptMessage{{
				Role:    mcpInfraUsecases.RoleAssistant,
				Content: &mcpInfraUsecases.TextContent{Text: "You use this great Git commit history retriever well."},
			}},
		}, nil
	})
	return s
}

func createConfigFromRequest(request *mcpInfraUsecases.CallToolRequest) (*config.Config, error) {
	var args struct {
		GitDir  *string `json:"git_dir"`
		Keyword string  `json:"keyword"`
		Since   string  `json:"since"`
		Until   string  `json:"until"`
	}
	if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
		return nil, err
	}
	if args.GitDir == nil {
		return nil, fmt.Errorf("git_dir is required")
	}
	cfg, err := config.NewConfig(*args.GitDir, args.Keyword, args.Since, args.Until)
	if err != nil {
		return nil, fmt.Errorf("MCPリクエストからConfigを作成するのに失敗しました: %w", err)
	}
	return cfg, nil
}

func handleGetCommitHistory(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	cfg, err := createConfigFromRequest(request)
	if err != nil {
		return nil, err
	}
	history, err := usecases.NewGitCommitHistoryService(cfg.GitDir, cfg).GetCommitHistory()
	if err != nil {
		return nil, fmt.Errorf("gitコミット履歴の取得に失敗しました: %w", err)
	}
	return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: history}}}, nil
}

func handleGetCommitHistoryWithDetails(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	cfg, err := createConfigFromRequest(request)
	if err != nil {
		return nil, err
	}
	history, err := usecases.NewGitCommitHistoryService(cfg.GitDir, cfg).GetCommitHistoryWithDetails()
	if err != nil {
		return nil, fmt.Errorf("gitコミット履歴と詳細の取得に失敗しました: %w", err)
	}
	return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: history}}}, nil
}

func createServer() (*mcpInfraUsecases.Server, error) {
	s := mcpInfra.NewServer("Git Commit History Retriever", "1.0.0")
	properties := []mcpInfraUsecases.Property{
		{Name: "git_dir", Type: "string", Required: true, Description: "Absolute path to the target Git directory"},
		{Name: "keyword", Type: "string", Description: "Search keyword (optional)"},
		{Name: "since", Type: "string", Description: "Start date (optional, YYYY-MM-DD format)"},
		{Name: "until", Type: "string", Description: "End date (optional, YYYY-MM-DD format)"},
	}
	tools := []struct {
		tool    *mcpInfraUsecases.Tool
		handler mcpInfraUsecases.ToolHandler
	}{
		{
			mcpInfra.NewTool(
				"get_git_commit_history",
				"Get Git commit history from the specified directory",
				properties...,
			),
			handleGetCommitHistory,
		},
		{
			mcpInfra.NewTool(
				"get_git_commit_history_with_details",
				"Get Git commit history with detailed information from the specified directory",
				properties...,
			),
			handleGetCommitHistoryWithDetails,
		},
	}
	for _, entry := range tools {
		if err := mcpInfra.AddTool(s, entry.tool, entry.handler); err != nil {
			return nil, err
		}
	}
	return addPromptIntoServer(s), nil
}

func BuildMcpServer() {
	s, err := createServer()
	if err == nil {
		err = mcpInfra.Run(context.Background(), s)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
