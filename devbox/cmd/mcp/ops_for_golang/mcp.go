package ops_for_golang

import (
	"context"
	"fmt"

	usecases "github.com/landmaster135/devbox/internal/ops_for_golang/usecases"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Mark3labs()

// #==============================================================#
// ##          Handlers                                          ##
// #==============================================================#
func handleTestCoverage(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	directory, err := request.RequireString("directory")
	if err != nil {
		return nil, err
	}

	grepPattern := request.GetString("grep_pattern", "")

	// GolangOpsServiceを初期化
	service := usecases.NewGolangOpsService()
	result, err := service.HandleTestCoverage(directory, grepPattern)
	if err != nil {
		return nil, fmt.Errorf("テストカバレッジの実行に失敗しました: %v", err)
	}

	return mcpInfra.NewToolResultText(result), nil
}

func handleTestCoverageProject(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	directory, err := request.RequireString("directory")
	if err != nil {
		return nil, err
	}

	// GolangOpsServiceを初期化
	service := usecases.NewGolangOpsService()
	result, err := service.HandleTestCoverageProject(directory)
	if err != nil {
		return nil, fmt.Errorf("プロジェクト全体のテストカバレッジの実行に失敗しました: %v", err)
	}

	return mcpInfra.NewToolResultText(result), nil
}

func handleCoverageFunc(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	coverageFile, err := request.RequireString("coverage_file")
	if err != nil {
		return nil, err
	}

	grepPattern := request.GetString("grep_pattern", "")

	// GolangOpsServiceを初期化
	service := usecases.NewGolangOpsService()
	result, err := service.HandleCoverageFunc(coverageFile, grepPattern)
	if err != nil {
		return nil, fmt.Errorf("カバレッジ関数情報の取得に失敗しました: %v", err)
	}

	return mcpInfra.NewToolResultText(result), nil
}

func handleGoRun(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	executionFile, err := request.RequireString("execution_file")
	if err != nil {
		return nil, err
	}

	rootDirectory, err := request.RequireString("root_directory")
	if err != nil {
		return nil, err
	}

	parameters := request.GetString("parameters", "")

	// GolangOpsServiceを初期化
	service := usecases.NewGolangOpsService()
	result, err := service.HandleGoRun(executionFile, rootDirectory, parameters)
	if err != nil {
		return nil, fmt.Errorf("go runの実行に失敗しました: %v", err)
	}

	return mcpInfra.NewToolResultText(result), nil
}

// #==============================================================#
// ##          Servers                                           ##
// #==============================================================#
func setGolangOpsServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	// ツール: テストカバレッジ取得
	testCoverageTool := mcpInfra.NewTool(
		"golang_test_coverage",
		mcpInfra.WithDescription("Get test coverage for Go development (`go test -cover ./...`)"),
		mcpInfra.WithString(
			"directory",
			mcpInfra.Required(),
			mcpInfra.Description("Absolute path to the target directory"),
		),
		mcpInfra.WithString(
			"grep_pattern",
			mcpInfra.Description("Regular expression pattern for output filtering (optional)"),
		),
	)
	mcpInfra.AddTool(s, testCoverageTool, handleTestCoverage)

	// ツール: プロジェクト全体のテストカバレッジ取得
	testCoverageProjectTool := mcpInfra.NewTool(
		"golang_test_coverage_project",
		mcpInfra.WithDescription("Get project-wide test coverage and generate HTML report for Go development (requires go.mod in target directory)"),
		mcpInfra.WithString(
			"directory",
			mcpInfra.Required(),
			mcpInfra.Description("Absolute path to the project directory (must contain go.mod)"),
		),
	)
	mcpInfra.AddTool(s, testCoverageProjectTool, handleTestCoverageProject)

	// ツール: カバレッジファイルから関数情報取得
	coverageFuncTool := mcpInfra.NewTool(
		"golang_coverage_func",
		mcpInfra.WithDescription("Display function-level coverage information from coverage file (`go tool cover -func=coverage.out`)"),
		mcpInfra.WithString(
			"coverage_file",
			mcpInfra.Required(),
			mcpInfra.Description("Absolute path to the coverage file (e.g., coverage.out). The directory containing  that coverage file also must contain go.mod."),
		),
		mcpInfra.WithString(
			"grep_pattern",
			mcpInfra.Description("Regular expression pattern for output filtering (optional)"),
		),
	)
	mcpInfra.AddTool(s, coverageFuncTool, handleCoverageFunc)

	// ツール: go run実行
	goRunTool := mcpInfra.NewTool(
		"golang_run",
		mcpInfra.WithDescription("Execute CLI tools for Go development (`go run`)"),
		mcpInfra.WithString(
			"execution_file",
			mcpInfra.Required(),
			mcpInfra.Description("Absolute path to the Go file to execute (e.g., /path/to/main.go)"),
		),
		mcpInfra.WithString(
			"root_directory",
			mcpInfra.Required(),
			mcpInfra.Description("Absolute path to the root directory where go run command should be executed"),
		),
		mcpInfra.WithString(
			"parameters",
			mcpInfra.Description("Runtime parameters (optional)"),
		),
	)
	mcpInfra.AddTool(s, goRunTool, handleGoRun)

	return s
}

func addPromptIntoServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	prompt := mcpInfra.NewPrompt(
		"golang_ops_prompt",
		mcpInfra.WithPromptDescription("Go開発用操作ツールのシステムプロンプト"),
	)
	mcpInfra.AddPrompt(s, prompt, func(ctx context.Context, request mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "Go開発でよく使用するコマンドを効率的に実行するためのツールです。",
			Messages: []mcpInfraUsecases.PromptMessage{
				{
					Role: mcpInfraUsecases.RoleAssistant,
					Content: mcpInfra.NewTextContent(`このツールは、Go開発でよく実行するコマンドを自動化します。

利用可能な機能:
- golang_test_coverage: テストカバレッジ取得
- golang_test_coverage_project: プロジェクト全体のカバレッジ取得とHTMLレポート生成
- golang_coverage_func: カバレッジファイルから関数レベル情報表示
- golang_run: go runでCLIツール実行

grepパターンを使用して出力をフィルタリングすることも可能です。`),
				},
			},
		}, nil
	})
	return s
}

func createGolangOpsServer() *mcpInfraUsecases.MCPServer {
	s := mcpInfra.NewMCPServer(
		"Golang Operations",
		"1.0.0",
		mcpInfra.WithResourceCapabilities(true, true),
		mcpInfra.WithPromptCapabilities(true),
		mcpInfra.WithLogging(),
	)
	s = setGolangOpsServer(s)
	s = addPromptIntoServer(s)
	return s
}

func BuildGolangOpsServer() {
	s := createGolangOpsServer()
	if err := mcpInfra.ServeStdio(s); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
