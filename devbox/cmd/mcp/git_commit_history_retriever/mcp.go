package git_commit_history_retriever

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/landmaster135/devbox/internal/git_commit_history_retriever/config"
	"github.com/landmaster135/devbox/internal/git_commit_history_retriever/usecases"
	"github.com/landmaster135/devbox/internal/mcp_infra_official/infrastructures/official"
	mcpinfra "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var mcpInfra = mcpinfra.NewService(nil).Official()

func addPromptIntoServer(s *mcp.Server) *mcp.Server {
	mcpInfra.AddPrompt(s, &mcp.Prompt{Name: "git_commit_history_prompt", Description: "This is a prompt for the Git commit history retriever."}, func(context.Context, *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		return &mcp.GetPromptResult{Description: "System prompt for the Git commit history retriever.", Messages: []*mcp.PromptMessage{{Role: mcpinfra.RoleAssistant, Content: &mcp.TextContent{Text: "You use this great Git commit history retriever well."}}}}, nil
	})
	return s
}

func createConfigFromRequest(request *mcp.CallToolRequest) (*config.Config, error) {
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

func handleGetCommitHistory(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	cfg, err := createConfigFromRequest(request)
	if err != nil {
		return nil, err
	}
	history, err := usecases.NewGitCommitHistoryService(cfg.GitDir, cfg).GetCommitHistory()
	if err != nil {
		return nil, fmt.Errorf("gitコミット履歴の取得に失敗しました: %w", err)
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: history}}}, nil
}

func handleGetCommitHistoryWithDetails(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	cfg, err := createConfigFromRequest(request)
	if err != nil {
		return nil, err
	}
	history, err := usecases.NewGitCommitHistoryService(cfg.GitDir, cfg).GetCommitHistoryWithDetails()
	if err != nil {
		return nil, fmt.Errorf("gitコミット履歴と詳細の取得に失敗しました: %w", err)
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: history}}}, nil
}

func createServer() (*mcp.Server, error) {
	s := mcpInfra.NewServer("Git Commit History Retriever", "1.0.0")
	properties := []official.Property{
		{Name: "git_dir", Type: "string", Required: true, Description: "Absolute path to the target Git directory"},
		{Name: "keyword", Type: "string", Description: "Search keyword (optional)"},
		{Name: "since", Type: "string", Description: "Start date (optional, YYYY-MM-DD format)"},
		{Name: "until", Type: "string", Description: "End date (optional, YYYY-MM-DD format)"},
	}
	tools := []struct {
		tool    *mcp.Tool
		handler mcp.ToolHandler
	}{
		{official.NewTool("get_git_commit_history", "Get Git commit history from the specified directory", properties...), handleGetCommitHistory},
		{official.NewTool("get_git_commit_history_with_details", "Get Git commit history with detailed information from the specified directory", properties...), handleGetCommitHistoryWithDetails},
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
