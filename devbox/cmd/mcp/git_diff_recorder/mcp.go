package git_diff_recorder

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/landmaster135/devbox/internal/git_diff_recorder/config"
	"github.com/landmaster135/devbox/internal/git_diff_recorder/usecases"
	"github.com/landmaster135/devbox/internal/mcp_infra_official/infrastructures/official"
	mcpinfra "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var mcpInfra = mcpinfra.NewService(nil).Official()

func handleGetGitDiff(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: diff}}}, nil
}

func addPromptIntoServer(s *mcp.Server) *mcp.Server {
	mcpInfra.AddPrompt(s, &mcp.Prompt{Name: "git_diff_prompt", Description: "This is a prompt for the Git diff recorder."}, func(context.Context, *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		return &mcp.GetPromptResult{Description: "System prompt for the Git diff recorder.", Messages: []*mcp.PromptMessage{{Role: mcpinfra.RoleAssistant, Content: &mcp.TextContent{Text: "You use this great Git diff recorder well."}}}}, nil
	})
	return s
}

func createServer() (*mcp.Server, error) {
	s := mcpInfra.NewServer("Git Diff Recorder", "1.0.0")
	tool := official.NewTool("get_git_diff", "Get Git diff from the specified directory",
		official.Property{Name: "git_dir", Type: "string", Required: true, Description: "Absolute path to the target Git directory"},
		official.Property{Name: "staged_only", Type: "boolean", Description: "Whether to get only staged diff (default: false)"})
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
