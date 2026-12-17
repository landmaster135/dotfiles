package timezone

import (
	"context"
	"fmt"

	usecases "github.com/landmaster135/devbox/internal/timezone/usecases"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Mark3labs()

// #==============================================================#
// ##          Handlers                                          ##
// #==============================================================#
func handleGetCurrentTimezone(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	timezone, err := request.RequireString("timezone")
	if err != nil {
		return nil, err
	}

	service := usecases.NewTimezoneService()
	result, err := service.HandleGetCurrentTime(timezone)
	if err != nil {
		return nil, err
	}

	return mcpInfra.NewToolResultText(result), nil
}

func handleConvertTimezone(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	datetime, err := request.RequireString("datetime")
	if err != nil {
		return nil, err
	}
	fromTimezone, err := request.RequireString("from_timezone")
	if err != nil {
		return nil, err
	}
	toTimezone, err := request.RequireString("to_timezone")
	if err != nil {
		return nil, err
	}

	service := usecases.NewTimezoneService()
	result, err := service.HandleConvertTime(datetime, fromTimezone, toTimezone)
	if err != nil {
		return nil, err
	}

	return mcpInfra.NewToolResultText(result), nil
}

func handleListAvailableTimezones(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	service := usecases.NewTimezoneService()
	result, err := service.HandleListAvailableTimezones()
	if err != nil {
		return nil, err
	}

	return mcpInfra.NewToolResultText(result), nil
}

// #==============================================================#
// ##          Servers                                           ##
// #==============================================================#
func setTimezoneToolsServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	// 現在時刻を取得するツール
	getCurrentTool := mcpInfra.NewTool("get-current-timezone",
		mcpInfra.WithDescription("Get the current time in the specified timezone"),
		mcpInfra.WithString("timezone",
			mcpInfra.Required(),
			mcpInfra.Description("The timezone to get the current time for"),
		),
	)
	mcpInfra.AddTool(s, getCurrentTool, handleGetCurrentTimezone)

	// 時刻変換ツール
	convertTool := mcpInfra.NewTool("convert-timezone",
		mcpInfra.WithDescription("Convert time between timezones"),
		mcpInfra.WithString("datetime",
			mcpInfra.Required(),
			mcpInfra.Description("The date and time to convert (e.g. 2025-03-31 12:00:00)"),
		),
		mcpInfra.WithString("from_timezone",
			mcpInfra.Required(),
			mcpInfra.Description("The source timezone"),
		),
		mcpInfra.WithString("to_timezone",
			mcpInfra.Required(),
			mcpInfra.Description("The target timezone"),
		),
	)
	mcpInfra.AddTool(s, convertTool, handleConvertTimezone)

	// 利用可能なタイムゾーンを取得するツール
	listTool := mcpInfra.NewTool("list-available-timezones",
		mcpInfra.WithDescription("List all available timezones"),
	)
	mcpInfra.AddTool(s, listTool, handleListAvailableTimezones)

	return s
}

func addPromptIntoServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	prompt := mcpInfra.NewPrompt("system_prompt_01",
		mcpInfra.WithPromptDescription("This is a prompt for the timezone client."),
	)
	mcpInfra.AddPrompt(s, prompt, func(ctx context.Context, request mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for the timezone client.",
			Messages: []mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: mcpInfra.NewTextContent("You use this great client for timezone well."),
				},
			},
		}, nil
	})
	return s
}

func createTimezoneServer() *mcpInfraUsecases.MCPServer {
	s := mcpInfra.NewMCPServer(
		"Timezone Service",
		"1.0.0",
		mcpInfra.WithResourceCapabilities(true, true),
		mcpInfra.WithPromptCapabilities(true),
		mcpInfra.WithLogging(),
	)
	s = setTimezoneToolsServer(s)
	s = addPromptIntoServer(s)
	return s
}

// BuildTimezoneServer はタイムゾーンMCPサーバーを構築する関数です
func BuildTimezoneServer() {
	s := createTimezoneServer()
	if err := mcpInfra.ServeStdio(s); err != nil {
		fmt.Printf("サーバーエラー: %v\n", err)
	}
}
