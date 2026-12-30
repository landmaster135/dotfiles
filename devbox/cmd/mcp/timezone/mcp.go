package timezone

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
	"github.com/landmaster135/devbox/internal/timezone/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Official()

func requiredString(request *mcpInfraUsecases.CallToolRequest, key string) (string, error) {
	var args map[string]json.RawMessage
	if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
		return "", err
	}
	var value string
	if raw, ok := args[key]; !ok {
		return "", fmt.Errorf("required argument %q not found", key)
	} else if err := json.Unmarshal(raw, &value); err != nil {
		return "", err
	}
	return value, nil
}
func textResult(value string) *mcpInfraUsecases.CallToolResult {
	return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: value}}}
}

func handleGetCurrentTimezone(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	tz, err := requiredString(request, "timezone")
	if err != nil {
		return nil, err
	}
	result, err := usecases.NewTimezoneService().HandleGetCurrentTime(tz)
	if err != nil {
		return nil, err
	}
	return textResult(result), nil
}
func handleConvertTimezone(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	datetime, err := requiredString(request, "datetime")
	if err != nil {
		return nil, err
	}
	from, err := requiredString(request, "from_timezone")
	if err != nil {
		return nil, err
	}
	to, err := requiredString(request, "to_timezone")
	if err != nil {
		return nil, err
	}
	result, err := usecases.NewTimezoneService().HandleConvertTime(datetime, from, to)
	if err != nil {
		return nil, err
	}
	return textResult(result), nil
}
func handleListAvailableTimezones(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	result, err := usecases.NewTimezoneService().HandleListAvailableTimezones()
	if err != nil {
		return nil, err
	}
	return textResult(result), nil
}

func setTimezoneToolsServer(s *mcpInfraUsecases.Server) (*mcpInfraUsecases.Server, error) {
	tools := []struct {
		tool    *mcpInfraUsecases.Tool
		handler mcpInfraUsecases.ToolHandler
	}{
		{mcpInfra.NewTool(
			"get-current-timezone",
			"Get the current time in the specified timezone",
			mcpInfraUsecases.Property{
				Name:        "timezone",
				Type:        "string",
				Required:    true,
				Description: "The timezone to get the current time for",
			},
		), handleGetCurrentTimezone},
		{mcpInfra.NewTool(
			"convert-timezone",
			"Convert time between timezones",
			mcpInfraUsecases.Property{
				Name:        "datetime",
				Type:        "string",
				Required:    true,
				Description: "The date and time to convert (e.g. 2025-03-31 12:00:00)",
			},
			mcpInfraUsecases.Property{
				Name:        "from_timezone",
				Type:        "string",
				Required:    true,
				Description: "The source timezone",
			},
			mcpInfraUsecases.Property{
				Name:        "to_timezone",
				Type:        "string",
				Required:    true,
				Description: "The target timezone",
			},
		), handleConvertTimezone},
		{mcpInfra.NewTool(
			"list-available-timezones",
			"List all available timezones",
		), handleListAvailableTimezones},
	}
	for _, entry := range tools {
		if err := mcpInfra.AddTool(s, entry.tool, entry.handler); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func createTimezoneServer() (*mcpInfraUsecases.Server, error) {
	s := mcpInfra.NewServer("Timezone Service", "1.0.0")
	if _, err := setTimezoneToolsServer(s); err != nil {
		return nil, err
	}
	mcpInfra.AddPrompt(s, &mcpInfraUsecases.Prompt{
		Name:        "system_prompt_01",
		Description: "This is a prompt for the timezone client.",
	}, func(context.Context, *mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for the timezone client.",
			Messages: []*mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: &mcpInfraUsecases.TextContent{Text: "You use this great client for timezone well."},
				},
			},
		}, nil
	})
	return s, nil
}

func BuildTimezoneServer() {
	s, err := createTimezoneServer()
	if err == nil {
		err = mcpInfra.Run(context.Background(), s)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "サーバーエラー: %v\n", err)
		os.Exit(1)
	}
}
