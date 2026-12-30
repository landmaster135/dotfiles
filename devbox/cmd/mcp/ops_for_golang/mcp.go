package ops_for_golang

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/landmaster135/devbox/internal/mcp_infra_official/infrastructures/official"
	mcpinfra "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
	usecases "github.com/landmaster135/devbox/internal/ops_for_golang/usecases"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var mcpInfra = mcpinfra.NewService(nil).Official()

type arguments struct {
	Directory     string `json:"directory"`
	GrepPattern   string `json:"grep_pattern"`
	CoverageFile  string `json:"coverage_file"`
	ExecutionFile string `json:"execution_file"`
	RootDirectory string `json:"root_directory"`
	Parameters    string `json:"parameters"`
}

func execute(ctx context.Context, req *mcp.CallToolRequest, action func(arguments) (string, error)) (*mcp.CallToolResult, error) {
	var args arguments
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}
	result, err := action(args)
	if err != nil {
		return nil, err
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: result}}}, nil
}

func handleTestCoverage(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return execute(ctx, req, func(a arguments) (string, error) {
		return usecases.NewGolangOpsService().HandleTestCoverage(a.Directory, a.GrepPattern)
	})
}
func handleTestCoverageProject(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return execute(ctx, req, func(a arguments) (string, error) {
		return usecases.NewGolangOpsService().HandleTestCoverageProject(a.Directory)
	})
}
func handleCoverageFunc(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return execute(ctx, req, func(a arguments) (string, error) {
		return usecases.NewGolangOpsService().HandleCoverageFunc(a.CoverageFile, a.GrepPattern)
	})
}
func handleGoRun(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return execute(ctx, req, func(a arguments) (string, error) {
		return usecases.NewGolangOpsService().HandleGoRun(a.ExecutionFile, a.RootDirectory, a.Parameters)
	})
}

func createGolangOpsServer() (*mcp.Server, error) {
	s := mcpInfra.NewServer("Golang Operations", "1.0.0")
	tools := []struct {
		tool    *mcp.Tool
		handler mcp.ToolHandler
	}{
		{official.NewTool("golang_test_coverage", "Get test coverage for Go development (`go test -cover ./...`)",
			official.Property{Name: "directory", Type: "string", Required: true, Description: "Absolute path to the target directory"},
			official.Property{Name: "grep_pattern", Type: "string", Description: "Regular expression pattern for output filtering (optional)"}), handleTestCoverage},
		{official.NewTool("golang_test_coverage_project", "Get project-wide test coverage and generate HTML report for Go development (requires go.mod in target directory)",
			official.Property{Name: "directory", Type: "string", Required: true, Description: "Absolute path to the project directory (must contain go.mod)"}), handleTestCoverageProject},
		{official.NewTool("golang_coverage_func", "Display function-level coverage information from coverage file (`go tool cover -func=coverage.out`)",
			official.Property{Name: "coverage_file", Type: "string", Required: true, Description: "Absolute path to the coverage file (e.g., coverage.out). The directory containing that coverage file also must contain go.mod."},
			official.Property{Name: "grep_pattern", Type: "string", Description: "Regular expression pattern for output filtering (optional)"}), handleCoverageFunc},
		{official.NewTool("golang_run", "Execute CLI tools for Go development (`go run`)",
			official.Property{Name: "execution_file", Type: "string", Required: true, Description: "Absolute path to the Go file to execute (e.g., /path/to/main.go)"},
			official.Property{Name: "root_directory", Type: "string", Required: true, Description: "Absolute path to the root directory where go run command should be executed"},
			official.Property{Name: "parameters", Type: "string", Description: "Runtime parameters (optional)"}), handleGoRun},
	}
	for _, entry := range tools {
		if err := mcpInfra.AddTool(s, entry.tool, entry.handler); err != nil {
			return nil, err
		}
	}
	mcpInfra.AddPrompt(s, &mcp.Prompt{Name: "golang_ops_prompt", Description: "Go開発用操作ツールのシステムプロンプト"}, func(context.Context, *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		return &mcp.GetPromptResult{Description: "Go開発でよく使用するコマンドを効率的に実行するためのツールです。", Messages: []*mcp.PromptMessage{{Role: mcpinfra.RoleAssistant, Content: &mcp.TextContent{Text: `このツールは、Go開発でよく実行するコマンドを自動化します。

利用可能な機能:
- golang_test_coverage: テストカバレッジ取得
- golang_test_coverage_project: プロジェクト全体のカバレッジ取得とHTMLレポート生成
- golang_coverage_func: カバレッジファイルから関数レベル情報表示
- golang_run: go runでCLIツール実行

grepパターンを使用して出力をフィルタリングすることも可能です。`}}}}, nil
	})
	return s, nil
}

func BuildGolangOpsServer() {
	s, err := createGolangOpsServer()
	if err == nil {
		err = mcpInfra.Run(context.Background(), s)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
