package open_weather_map

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
	"github.com/landmaster135/devbox/internal/open_weather_map/config"
	"github.com/landmaster135/devbox/internal/open_weather_map/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Official()

type EnvironmentProvider interface{ GetEnv(string) string }
type StandardEnvironmentProvider struct{}

func (*StandardEnvironmentProvider) GetEnv(key string) string { return os.Getenv(key) }

func createConfigFromEnv(envProvider EnvironmentProvider, city string, maxDays int) (*config.Config, error) {
	apiKey := envProvider.GetEnv("OPENWEATHER_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("環境変数OPENWEATHER_API_KEYが設定されていません")
	}
	return config.NewConfig(apiKey, city, maxDays)
}

func handleGetWeatherForecast(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	var args struct {
		City    string `json:"city"`
		MaxDays int    `json:"max_days"`
	}
	if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
		return nil, err
	}
	cfg, err := createConfigFromEnv(&StandardEnvironmentProvider{}, args.City, args.MaxDays)
	if err != nil {
		return nil, fmt.Errorf("設定の作成に失敗しました: %w", err)
	}
	result, err := usecases.NewWeatherService().HandleWeatherForecast(cfg.APIKey, cfg.City, cfg.MaxDays)
	if err != nil {
		return nil, fmt.Errorf("天気予報の取得に失敗しました: %w", err)
	}
	return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: result}}}, nil
}

func createOpenWeatherMapServer() (*mcpInfraUsecases.Server, error) {
	s := mcpInfra.NewServer("OpenWeather Map", "1.0.0")
	tool := mcpInfra.NewTool(
		"get_weather_forecast",
		"Get weather forecast for specified city using OpenWeather API",
		mcpInfraUsecases.Property{
			Name:        "city",
			Type:        "string",
			Required:    true,
			Description: "City name (e.g., Tokyo,JP, London,UK, New York,US)",
		},
		mcpInfraUsecases.Property{
			Name:        "max_days",
			Type:        "integer",
			Required:    true,
			Description: "Maximum number of days for forecast (1-5 days)",
		},
	)
	if err := mcpInfra.AddTool(s, tool, handleGetWeatherForecast); err != nil {
		return nil, err
	}
	mcpInfra.AddPrompt(s, &mcpInfraUsecases.Prompt{
		Name:        "openweather_forecast_prompt",
		Description: "This is an OpenWeather API forecast prompt",
	}, func(context.Context, *mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for OpenWeather API forecast.",
			Messages: []*mcpInfraUsecases.PromptMessage{{
				Role: mcpInfraUsecases.RoleAssistant,
				Content: &mcpInfraUsecases.TextContent{
					Text: "You can use this tool to get weather forecasts for any city using the OpenWeather API. " +
						"The tool requires OPENWEATHER_API_KEY environment variable to be set. " +
						"Specify city names in the format 'City,CountryCode' (e.g., Tokyo,JP, London,UK).",
				},
			}},
		}, nil
	})
	return s, nil
}

func BuildOpenWeatherMapServer() {
	s, err := createOpenWeatherMapServer()
	if err == nil {
		err = mcpInfra.Run(context.Background(), s)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
