package arithmetic_calculator

import (
	"context"
	"fmt"

	usecases "github.com/landmaster135/devbox/internal/arithmetic_calculator/usecases"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Mark3labs()

// #==============================================================#
// ##          Handlers                                          ##
// #==============================================================#
func handleToCalculate(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	op, err := request.RequireString("operation")
	if err != nil {
		return nil, err
	}

	x, err := request.RequireFloat("x")
	if err != nil {
		return nil, err
	}

	y, err := request.RequireFloat("y")
	if err != nil {
		return nil, err
	}

	// CalculatorServiceを初期化
	service := usecases.NewCalculatorService()
	result, err := service.HandleToCalculate(op, x, y)
	if err != nil {
		return nil, fmt.Errorf("パラメータを用いた算術計算に失敗しました: %v", err)
	}

	return mcpInfra.FormatNumberResult(result), nil
}

func handleToCalculateWithArray(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	op, err := request.RequireString("operation")
	if err != nil {
		return nil, err
	}

	numbers, err := request.RequireFloatSlice("numbers")
	if err != nil {
		return nil, err
	}

	service := usecases.NewCalculatorService()
	result, err := service.HandleToCalculateWithArray(op, numbers)
	if err != nil {
		return nil, fmt.Errorf("配列を用いた算術計算に失敗しました: %v", err)
	}

	return mcpInfra.FormatNumberResult(result), nil
}

func handleToEvaluateLineCount(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {

	// 必須パラメータの取得
	filePath, err := request.RequireString("file_path")
	if err != nil {
		return nil, err
	}

	threshold, err := request.RequireFloat("threshold")
	if err != nil {
		return nil, err
	}

	// FileEvaluatorServiceを初期化
	service := usecases.NewFileEvaluatorService()
	jsonResult, err := service.HandleToEvaluateLineCount(filePath, int(threshold))
	if err != nil {
		return nil, fmt.Errorf("配列を用いた算術計算に失敗しました: %v", err)
	}

	return mcpInfra.NewToolResultText(string(jsonResult)), nil
}

// #==============================================================#
// ##          Servers                                           ##
// #==============================================================#
func setTwoNumbersInputtingCalcServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	tool := mcpInfra.NewTool(
		"calculate",
		mcpInfra.WithDescription("Perform basic arithmetic calculations with two numbers"),
		mcpInfra.WithString("operation",
			mcpInfra.Required(),
			mcpInfra.Description("The arithmetic operation to perform"),
			mcpInfra.Enum("add", "subtract", "multiply", "divide"),
		),
		mcpInfra.WithNumber("x",
			mcpInfra.Required(),
			mcpInfra.Description("First number"),
		),
		mcpInfra.WithNumber("y",
			mcpInfra.Required(),
			mcpInfra.Description("Second number"),
		),
	)
	mcpInfra.AddTool(s, tool, handleToCalculate)

	toolWithArray := mcpInfra.NewTool(
		"calculate_with_multiple_numbers",
		mcpInfra.WithDescription("Perform basic arithmetic calculations with multiple numbers"),
		mcpInfra.WithString(
			"operation",
			mcpInfra.Required(),
			mcpInfra.Description("The arithmetic operation to perform with multiple numbers"),
			mcpInfra.Enum("sum"),
		),
		mcpInfra.WithArray(
			"numbers",
			mcpInfra.Required(),
			mcpInfra.Description("Multiple numbers"),
		),
	)
	mcpInfra.AddTool(s, toolWithArray, handleToCalculateWithArray)

	return s
}

// setFileLineCountEvaluatorServer はファイルの行数評価ツールを提供するMCPサーバを設定します
func setFileLineCountEvaluatorServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {

	// ツール: ファイルの行数評価
	tool := mcpInfra.NewTool(
		"evaluate_line_count",
		mcpInfra.WithDescription("ファイルの行数が指定された閾値より大きいかどうかを評価します"),
		mcpInfra.WithString(
			"file_path",
			mcpInfra.Required(),
			mcpInfra.Description("評価するファイルの絶対パス"),
		),
		mcpInfra.WithNumber(
			"threshold",
			mcpInfra.Required(),
			mcpInfra.Description("比較する行数の閾値"),
		),
	)
	mcpInfra.AddTool(s, tool, handleToEvaluateLineCount)

	return s
}

func addPromptIntoServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	prompt := mcpInfra.NewPrompt(
		"system_prompt_01",
		mcpInfra.WithPromptDescription("This is an arithmetic calculator prompt"),
	)
	mcpInfra.AddPrompt(s, prompt, func(ctx context.Context, request mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for arithmetic calculator.",
			Messages: []mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: mcpInfra.NewTextContent("You use this accurate calculator well."),
				},
			},
		}, nil
	})
	return s
}

func createArithCalcServer() *mcpInfraUsecases.MCPServer {
	s := mcpInfra.NewMCPServer(
		"Arithmetic Calculator",
		"1.0.0",
		mcpInfra.WithResourceCapabilities(true, true),
		mcpInfra.WithPromptCapabilities(true),
		mcpInfra.WithLogging(),
	)
	s = setTwoNumbersInputtingCalcServer(s)
	s = setFileLineCountEvaluatorServer(s)
	s = addPromptIntoServer(s)
	return s
}

func BuildArithCalculatorServer() {
	s := createArithCalcServer()
	if err := mcpInfra.ServeStdio(s); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
