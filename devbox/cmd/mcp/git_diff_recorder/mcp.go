package git_diff_recorder

import (
	"context"
	"fmt"

	config "github.com/landmaster135/devbox/internal/git_diff_recorder/config"
	usecases "github.com/landmaster135/devbox/internal/git_diff_recorder/usecases"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Mark3labs()

func handleGetGitDiff(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	gitDir, err := request.RequireString("git_dir")
	if err != nil {
		return nil, err
	}

	stagedOnly := request.GetBool("staged_only", false)

	// 設定を作成
	cfg := &config.Config{
		GitDir:     gitDir,
		StagedOnly: stagedOnly,
	}

	// GitDiffGeneratorServiceを作成
	service := usecases.NewGitDiffGeneratorService(gitDir, cfg)

	// 詳細差分を取得
	detailedDiff, err := service.GetCurrentDetailedDiff()
	if err != nil {
		return nil, fmt.Errorf("git差分の取得に失敗しました: %v", err)
	}

	return mcpInfra.NewToolResultText(detailedDiff), nil
}

func addPromptIntoServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	prompt := mcpInfra.NewPrompt("git_diff_prompt",
		mcpInfra.WithPromptDescription("This is a prompt for the Git diff recorder."),
	)
	mcpInfra.AddPrompt(s, prompt, func(ctx context.Context, request mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for the Git diff recorder.",
			Messages: []mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: mcpInfra.NewTextContent("You use this great Git diff recorder well."),
				},
			},
		}, nil
	})
	return s
}

func BuildMcpServer() {
	s := mcpInfra.NewMCPServer(
		"Git Diff Recorder",
		"1.0.0",
		mcpInfra.WithResourceCapabilities(true, true),
		mcpInfra.WithPromptCapabilities(true),
		mcpInfra.WithLogging(),
	)

	tool := mcpInfra.NewTool("get_git_diff",
		mcpInfra.WithDescription("Get Git diff from the specified directory"),
		mcpInfra.WithString("git_dir",
			mcpInfra.Required(),
			mcpInfra.Description("Absolute path to the target Git directory"),
		),
		mcpInfra.WithBoolean("staged_only",
			mcpInfra.Description("Whether to get only staged diff (default: false)"),
		),
	)

	mcpInfra.AddTool(s, tool, handleGetGitDiff)

	// プロンプト
	s = addPromptIntoServer(s)

	if err := mcpInfra.ServeStdio(s); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
