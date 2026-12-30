package arithmetic_calculator

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	calculator "github.com/landmaster135/devbox/internal/arithmetic_calculator/usecases"
	"github.com/landmaster135/devbox/internal/mcp_infra_official/infrastructures/official"
	mcpinfra "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var mcpInfra = mcpinfra.NewService(nil).Official()

func textResult(value string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: value}}}
}

func handleToCalculate(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		Operation string  `json:"operation"`
		X         float64 `json:"x"`
		Y         float64 `json:"y"`
	}
	if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
		return nil, err
	}
	result, err := calculator.NewCalculatorService().HandleToCalculate(args.Operation, args.X, args.Y)
	if err != nil {
		return nil, fmt.Errorf("算術計算に失敗しました: %w", err)
	}
	return textResult(fmt.Sprintf("%.2f", result)), nil
}

func handleToCalculateWithArray(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		Operation string    `json:"operation"`
		Numbers   []float64 `json:"numbers"`
	}
	if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
		return nil, err
	}
	result, err := calculator.NewCalculatorService().HandleToCalculateWithArray(args.Operation, args.Numbers)
	if err != nil {
		return nil, fmt.Errorf("配列の算術計算に失敗しました: %w", err)
	}
	return textResult(fmt.Sprintf("%.2f", result)), nil
}

func handleToEvaluateLineCount(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		FilePath  string  `json:"file_path"`
		Threshold float64 `json:"threshold"`
	}
	if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
		return nil, err
	}
	result, err := calculator.NewFileEvaluatorService().HandleToEvaluateLineCount(args.FilePath, int(args.Threshold))
	if err != nil {
		return nil, fmt.Errorf("行数評価に失敗しました: %w", err)
	}
	return textResult(string(result)), nil
}

func createArithCalcServer() (*mcp.Server, error) {
	s := mcpInfra.NewServer("Arithmetic Calculator", "1.0.0")
	tools := []struct {
		tool    *mcp.Tool
		handler mcp.ToolHandler
	}{
		{official.NewTool("calculate", "Perform basic arithmetic calculations with two numbers",
			official.Property{Name: "operation", Type: "string", Required: true, Description: "The arithmetic operation to perform", Enum: []string{"add", "subtract", "multiply", "divide"}},
			official.Property{Name: "x", Type: "number", Required: true, Description: "First number"},
			official.Property{Name: "y", Type: "number", Required: true, Description: "Second number"}), handleToCalculate},
		{official.NewTool("calculate_with_multiple_numbers", "Perform basic arithmetic calculations with multiple numbers",
			official.Property{Name: "operation", Type: "string", Required: true, Description: "The arithmetic operation to perform with multiple numbers", Enum: []string{"sum"}},
			official.Property{Name: "numbers", Type: "array", Required: true, Description: "Multiple numbers", Items: map[string]any{"type": "number"}}), handleToCalculateWithArray},
		{official.NewTool("evaluate_line_count", "ファイルの行数が指定された閾値より大きいかどうかを評価します",
			official.Property{Name: "file_path", Type: "string", Required: true, Description: "評価するファイルの絶対パス"},
			official.Property{Name: "threshold", Type: "number", Required: true, Description: "比較する行数の閾値"}), handleToEvaluateLineCount},
	}
	for _, entry := range tools {
		if err := mcpInfra.AddTool(s, entry.tool, entry.handler); err != nil {
			return nil, err
		}
	}
	mcpInfra.AddPrompt(s, &mcp.Prompt{Name: "system_prompt_01", Description: "This is an arithmetic calculator prompt"},
		func(context.Context, *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
			return &mcp.GetPromptResult{Description: "System prompt for arithmetic calculator.", Messages: []*mcp.PromptMessage{{Role: mcpinfra.RoleAssistant, Content: &mcp.TextContent{Text: "You use this accurate calculator well."}}}}, nil
		})
	return s, nil
}

func BuildArithCalculatorServer() {
	s, err := createArithCalcServer()
	if err == nil {
		err = mcpInfra.Run(context.Background(), s)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
