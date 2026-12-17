package datetime_calculator

import (
	"context"
	"fmt"

	usecases "github.com/landmaster135/devbox/internal/datetime_calculator/usecases"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Mark3labs()

func handleDatetimeCalc(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	op, err := request.RequireString("operation")
	if err != nil {
		return nil, err
	}

	year_1, err := request.RequireFloat("year_1")
	if err != nil {
		return nil, err
	}

	month_1, err := request.RequireFloat("month_1")
	if err != nil {
		return nil, err
	}

	day_1, err := request.RequireFloat("day_1")
	if err != nil {
		return nil, err
	}

	hour_1, err := request.RequireFloat("hour_1")
	if err != nil {
		return nil, err
	}

	minute_1, err := request.RequireFloat("minute_1")
	if err != nil {
		return nil, err
	}

	second_1, err := request.RequireFloat("second_1")
	if err != nil {
		return nil, err
	}

	duration_of_year, err := request.RequireFloat("duration_of_year")
	if err != nil {
		return nil, err
	}

	duration_of_month, err := request.RequireFloat("duration_of_month")
	if err != nil {
		return nil, err
	}

	duration_of_day, err := request.RequireFloat("duration_of_day")
	if err != nil {
		return nil, err
	}

	duration_of_hour, err := request.RequireFloat("duration_of_hour")
	if err != nil {
		return nil, err
	}

	duration_of_minute, err := request.RequireFloat("duration_of_minute")
	if err != nil {
		return nil, err
	}

	duration_of_second, err := request.RequireFloat("duration_of_second")
	if err != nil {
		return nil, err
	}

	// DatetimeCalculatorServiceを初期化
	service := usecases.NewDatetimeCalculatorService()
	result, err := service.HandleDatetimeCalc(op, year_1, month_1, day_1, hour_1, minute_1, second_1, duration_of_year, duration_of_month, duration_of_day, duration_of_hour, duration_of_minute, duration_of_second)
	if err != nil {
		return nil, fmt.Errorf("日時計算に失敗しました: %v", err)
	}

	return mcpInfra.NewToolResultText(result), nil
}

func handleTimeUnitSum(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	numbers, err := request.RequireFloatSlice("numbers")
	if err != nil {
		return nil, err
	}

	inputUnit, err := request.RequireString("input_unit")
	if err != nil {
		return nil, err
	}

	outputUnit, err := request.RequireString("output_unit")
	if err != nil {
		return nil, err
	}

	// DatetimeCalculatorServiceを初期化
	service := usecases.NewDatetimeCalculatorService()
	result, err := service.HandleTimeUnitSum(numbers, inputUnit, outputUnit)
	if err != nil {
		return nil, fmt.Errorf("時間単位合計計算に失敗しました: %v", err)
	}

	return mcpInfra.FormatNumberResult(result), nil
}

func handleTimeExtractionFromSentence(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	filePath := request.GetString("file_path", "")
	textInput := request.GetString("text_input", "")
	outputUnit, err := request.RequireString("output_unit")
	if err != nil {
		return nil, err
	}

	// DatetimeCalculatorServiceを初期化
	service := usecases.NewDatetimeCalculatorService()
	result, err := service.HandleTimeExtraction(filePath, textInput, outputUnit)
	if err != nil {
		return nil, fmt.Errorf("時間抽出に失敗しました: %v", err)
	}

	return mcpInfra.FormatNumberResult(result), nil
}

func addPromptIntoServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	prompt := mcpInfra.NewPrompt("system_prompt_01",
		mcpInfra.WithPromptDescription("This is a datetime calculator prompt"),
	)
	mcpInfra.AddPrompt(s, prompt, func(ctx context.Context, request mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for datetime calculator.",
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

func BuildTimeCalculatorServer() {
	s := mcpInfra.NewMCPServer(
		"Time Calculator",
		"1.0.0",
		mcpInfra.WithResourceCapabilities(true, true),
		mcpInfra.WithPromptCapabilities(true),
		mcpInfra.WithLogging(),
	)

	datetimeCalcTool := mcpInfra.NewTool("datetime_calc",
		mcpInfra.WithDescription("Perform basic time calculations"),
		mcpInfra.WithString("operation",
			mcpInfra.Required(),
			mcpInfra.Description("The operation to calculate datetime"),
			mcpInfra.Enum("add", "subtract"),
		),
		mcpInfra.WithNumber("year_1",
			mcpInfra.Required(),
			mcpInfra.Description("Year of first datetime"),
		),
		mcpInfra.WithNumber("month_1",
			mcpInfra.Required(),
			mcpInfra.Description("Month of first datetime"),
		),
		mcpInfra.WithNumber("day_1",
			mcpInfra.Required(),
			mcpInfra.Description("Day of first datetime"),
		),
		mcpInfra.WithNumber("hour_1",
			mcpInfra.Required(),
			mcpInfra.Description("Hour of first datetime"),
		),
		mcpInfra.WithNumber("minute_1",
			mcpInfra.Required(),
			mcpInfra.Description("Minute of first datetime"),
		),
		mcpInfra.WithNumber("second_1",
			mcpInfra.Required(),
			mcpInfra.Description("Second of first datetime"),
		),
		mcpInfra.WithNumber("duration_of_year",
			mcpInfra.Required(),
			mcpInfra.Description("Duration of year"),
		),
		mcpInfra.WithNumber("duration_of_month",
			mcpInfra.Required(),
			mcpInfra.Description("Duration of month"),
		),
		mcpInfra.WithNumber("duration_of_day",
			mcpInfra.Required(),
			mcpInfra.Description("Duration of day"),
		),
		mcpInfra.WithNumber("duration_of_hour",
			mcpInfra.Required(),
			mcpInfra.Description("Duration of hour"),
		),
		mcpInfra.WithNumber("duration_of_minute",
			mcpInfra.Required(),
			mcpInfra.Description("Duration of minute"),
		),
		mcpInfra.WithNumber("duration_of_second",
			mcpInfra.Required(),
			mcpInfra.Description("Duration of second"),
		),
	)
	mcpInfra.AddTool(s, datetimeCalcTool, handleDatetimeCalc)

	timeUnitSumTool := mcpInfra.NewTool("time_unit_sum",
		mcpInfra.WithDescription("Calculate sum of time values with unit conversion"),
		mcpInfra.WithArray("numbers",
			mcpInfra.Required(),
			mcpInfra.Description("Array of numbers to sum"),
		),
		mcpInfra.WithString("input_unit",
			mcpInfra.Required(),
			mcpInfra.Description("Input time unit"),
			mcpInfra.Enum("year", "month", "day", "hour", "minute", "second"),
		),
		mcpInfra.WithString("output_unit",
			mcpInfra.Required(),
			mcpInfra.Description("Output time unit"),
			mcpInfra.Enum("year", "month", "day", "hour", "minute", "second"),
		),
	)
	mcpInfra.AddTool(s, timeUnitSumTool, handleTimeUnitSum)

	// 新しいtime_extraction_from_sentenceツール
	timeExtractionTool := mcpInfra.NewTool("time_extraction_from_sentence",
		mcpInfra.WithDescription("Extract time values from text or file content"),
		mcpInfra.WithString("file_path",
			mcpInfra.Description("Absolute path to file (.md or .txt format)"),
		),
		mcpInfra.WithString("text_input",
			mcpInfra.Description("Text input to extract time from"),
		),
		mcpInfra.WithString("output_unit",
			mcpInfra.Required(),
			mcpInfra.Description("Output time unit"),
			mcpInfra.Enum("year", "month", "day", "hour", "minute", "second"),
		),
	)
	mcpInfra.AddTool(s, timeExtractionTool, handleTimeExtractionFromSentence)

	// プロンプト
	s = addPromptIntoServer(s)

	if err := mcpInfra.ServeStdio(s); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
