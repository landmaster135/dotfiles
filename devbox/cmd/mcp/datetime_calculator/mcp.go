package datetime_calculator

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	usecases "github.com/landmaster135/devbox/internal/datetime_calculator/usecases"
	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Official()

func textResult(value string) *mcpInfraUsecases.CallToolResult {
	return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: value}}}
}

func handleDatetimeCalc(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	var args map[string]json.RawMessage
	if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
		return nil, err
	}
	var op string
	if err := json.Unmarshal(args["operation"], &op); err != nil {
		return nil, fmt.Errorf("operation: %w", err)
	}
	keys := []string{
		"year_1",
		"month_1",
		"day_1",
		"hour_1",
		"minute_1",
		"second_1",
		"duration_of_year",
		"duration_of_month",
		"duration_of_day",
		"duration_of_hour",
		"duration_of_minute",
		"duration_of_second",
	}
	values := make([]float64, len(keys))
	for i, key := range keys {
		if err := json.Unmarshal(args[key], &values[i]); err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
	}
	result, err := usecases.NewDatetimeCalculatorService().HandleDatetimeCalc(
		op, values[0], values[1], values[2], values[3], values[4], values[5],
		values[6], values[7], values[8], values[9], values[10], values[11],
	)
	if err != nil {
		return nil, fmt.Errorf("日時計算に失敗しました: %w", err)
	}
	return textResult(result), nil
}

func handleTimeUnitSum(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	var args struct {
		Numbers    []float64 `json:"numbers"`
		InputUnit  string    `json:"input_unit"`
		OutputUnit string    `json:"output_unit"`
	}
	if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
		return nil, err
	}
	result, err := usecases.NewDatetimeCalculatorService().HandleTimeUnitSum(args.Numbers, args.InputUnit, args.OutputUnit)
	if err != nil {
		return nil, fmt.Errorf("時間単位合計計算に失敗しました: %w", err)
	}
	return textResult(fmt.Sprintf("%.2f", result)), nil
}

func handleTimeExtractionFromSentence(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	var args struct {
		FilePath   string `json:"file_path"`
		TextInput  string `json:"text_input"`
		OutputUnit string `json:"output_unit"`
	}
	if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
		return nil, err
	}
	result, err := usecases.NewDatetimeCalculatorService().HandleTimeExtraction(args.FilePath, args.TextInput, args.OutputUnit)
	if err != nil {
		return nil, fmt.Errorf("時間抽出に失敗しました: %w", err)
	}
	return textResult(fmt.Sprintf("%.2f", result)), nil
}

func createServer() (*mcpInfraUsecases.Server, error) {
	s := mcpInfra.NewServer("Time Calculator", "1.0.0")
	props := []mcpInfraUsecases.Property{{
		Name:        "operation",
		Type:        "string",
		Required:    true,
		Description: "The operation to calculate datetime",
		Enum:        []string{"add", "subtract"},
	}}
	for _, field := range []struct{ name, description string }{
		{"year_1", "Year of first datetime"},
		{"month_1", "Month of first datetime"},
		{"day_1", "Day of first datetime"},
		{"hour_1", "Hour of first datetime"},
		{"minute_1", "Minute of first datetime"},
		{"second_1", "Second of first datetime"},
		{"duration_of_year", "Duration of year"},
		{"duration_of_month", "Duration of month"},
		{"duration_of_day", "Duration of day"},
		{"duration_of_hour", "Duration of hour"},
		{"duration_of_minute", "Duration of minute"},
		{"duration_of_second", "Duration of second"},
	} {
		props = append(props, mcpInfraUsecases.Property{
			Name:        field.name,
			Type:        "number",
			Required:    true,
			Description: field.description,
		})
	}
	units := []string{"year", "month", "day", "hour", "minute", "second"}
	tools := []struct {
		tool    *mcpInfraUsecases.Tool
		handler mcpInfraUsecases.ToolHandler
	}{
		{mcpInfra.NewTool(
			"datetime_calc",
			"Perform basic time calculations",
			props...,
		), handleDatetimeCalc},
		{mcpInfra.NewTool(
			"time_unit_sum",
			"Calculate sum of time values with unit conversion",
			mcpInfraUsecases.Property{
				Name:        "numbers",
				Type:        "array",
				Required:    true,
				Description: "Array of numbers to sum",
				Items:       map[string]any{"type": "number"},
			},
			mcpInfraUsecases.Property{
				Name:        "input_unit",
				Type:        "string",
				Required:    true,
				Description: "Input time unit",
				Enum:        units,
			},
			mcpInfraUsecases.Property{
				Name:        "output_unit",
				Type:        "string",
				Required:    true,
				Description: "Output time unit",
				Enum:        units,
			},
		), handleTimeUnitSum},
		{mcpInfra.NewTool(
			"time_extraction_from_sentence",
			"Extract time values from text or file content",
			mcpInfraUsecases.Property{
				Name:        "file_path",
				Type:        "string",
				Description: "Absolute path to file (.md or .txt format)",
			},
			mcpInfraUsecases.Property{
				Name:        "text_input",
				Type:        "string",
				Description: "Text input to extract time from",
			},
			mcpInfraUsecases.Property{
				Name:        "output_unit",
				Type:        "string",
				Required:    true,
				Description: "Output time unit",
				Enum:        units,
			},
		), handleTimeExtractionFromSentence},
	}
	for _, entry := range tools {
		if err := mcpInfra.AddTool(s, entry.tool, entry.handler); err != nil {
			return nil, err
		}
	}
	mcpInfra.AddPrompt(s, &mcpInfraUsecases.Prompt{
		Name:        "system_prompt_01",
		Description: "This is a datetime calculator prompt",
	}, func(context.Context, *mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for datetime calculator.",
			Messages: []*mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: &mcpInfraUsecases.TextContent{Text: "You use this accurate calculator well."},
				},
			},
		}, nil
	})
	return s, nil
}

func BuildTimeCalculatorServer() {
	s, err := createServer()
	if err == nil {
		err = mcpInfra.Run(context.Background(), s)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
