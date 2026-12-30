package git_diff_recorder

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/landmaster135/devbox/internal/git_diff_recorder/config"
	"github.com/landmaster135/devbox/internal/git_diff_recorder/usecases"
	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Official()

func handleGetGitDiff(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	var args struct {
		GitDir     *string `json:"git_dir"`
		StagedOnly bool    `json:"staged_only"`
	}
	if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
		return nil, err
	}
	if args.GitDir == nil {
		return nil, fmt.Errorf("git_dir is required")
	}
	cfg := &config.Config{GitDir: *args.GitDir, StagedOnly: args.StagedOnly}
	diff, err := usecases.NewGitDiffGeneratorService(*args.GitDir, cfg).GetCurrentDetailedDiff()
	if err != nil {
		return nil, fmt.Errorf("git差分の取得に失敗しました: %w", err)
	}
	return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: diff}}}, nil
}

func addPromptIntoServer(s *mcpInfraUsecases.Server) *mcpInfraUsecases.Server {
	mcpInfra.AddPrompt(s, &mcpInfraUsecases.Prompt{
		Name:        "git_diff_prompt",
		Description: "This is a prompt for the Git diff recorder.",
	}, func(context.Context, *mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for the Git diff recorder.",
			Messages: []*mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: &mcpInfraUsecases.TextContent{Text: "You use this great Git diff recorder well."},
				},
			},
		}, nil
	})
	return s
}

func createServer() (*mcpInfraUsecases.Server, error) {
	s := mcpInfra.NewServer("Git Diff Recorder", "1.0.0")
	tool := mcpInfra.NewTool(
		"get_git_diff",
		"Get Git diff from the specified directory",
		mcpInfraUsecases.Property{
			Name:        "git_dir",
			Type:        "string",
			Required:    true,
			Description: "Absolute path to the target Git directory",
		},
		mcpInfraUsecases.Property{
			Name:        "staged_only",
			Type:        "boolean",
			Description: "Whether to get only staged diff (default: false)",
		},
	)
	if err := mcpInfra.AddTool(s, tool, handleGetGitDiff); err != nil {
		return nil, err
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
