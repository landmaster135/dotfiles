package open_weather_map

import (
	"context"
	"fmt"
	"os"

	config "github.com/landmaster135/devbox/internal/open_weather_map/config"
	usecases "github.com/landmaster135/devbox/internal/open_weather_map/usecases"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Mark3labs()

// #==============================================================#
// ##          Environment Provider Interface                   ##
// #==============================================================#

// EnvironmentProvider は環境変数を取得するためのインターフェース
type EnvironmentProvider interface {
	GetEnv(key string) string
}

// StandardEnvironmentProvider は標準の環境変数プロバイダー
type StandardEnvironmentProvider struct{}

// GetEnv は環境変数を取得する
func (p *StandardEnvironmentProvider) GetEnv(key string) string {
	return os.Getenv(key)
}

// #==============================================================#
// ##          Helper Functions                                 ##
// #==============================================================#

// createConfigFromEnv は環境変数とパラメータから設定を作成する
func createConfigFromEnv(envProvider EnvironmentProvider, city string, maxDays int) (*config.Config, error) {
	apiKey := envProvider.GetEnv("OPENWEATHER_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("環境変数OPENWEATHER_API_KEYが設定されていません")
	}

	return config.NewConfig(apiKey, city, maxDays)
}

// #==============================================================#
// ##          Handlers                                          ##
// #==============================================================#

// handleGetWeatherForecast は天気予報を取得するハンドラー
func handleGetWeatherForecast(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	// パラメータを取得
	city, err := request.RequireString("city")
	if err != nil {
		return nil, err
	}

	maxDaysInt, err := request.RequireInt("max_days")
	if err != nil {
		return nil, err
	}

	// 環境変数プロバイダーを作成
	envProvider := &StandardEnvironmentProvider{}

	// 設定を作成
	cfg, err := createConfigFromEnv(envProvider, city, maxDaysInt)
	if err != nil {
		return nil, fmt.Errorf("設定の作成に失敗しました: %v", err)
	}

	// WeatherServiceを初期化
	service := usecases.NewWeatherService()

	// 天気予報を取得
	result, err := service.HandleWeatherForecast(cfg.APIKey, cfg.City, cfg.MaxDays)
	if err != nil {
		return nil, fmt.Errorf("天気予報の取得に失敗しました: %v", err)
	}

	return mcpInfra.NewToolResultText(result), nil
}

// #==============================================================#
// ##          Servers                                           ##
// #==============================================================#

// setOpenWeatherMapServer は天気予報取得ツールを提供するMCPサーバを設定します
func setOpenWeatherMapServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	tool := mcpInfra.NewTool(
		"get_weather_forecast",
		mcpInfra.WithDescription("Get weather forecast for specified city using OpenWeather API"),
		mcpInfra.WithString(
			"city",
			mcpInfra.Required(),
			mcpInfra.Description("City name (e.g., Tokyo,JP, London,UK, New York,US)"),
		),
		mcpInfra.WithNumber(
			"max_days",
			mcpInfra.Required(),
			mcpInfra.Description("Maximum number of days for forecast (1-5 days)"),
		),
	)
	mcpInfra.AddTool(s, tool, handleGetWeatherForecast)

	return s
}

// addPromptIntoServer はプロンプトをサーバーに追加します
func addPromptIntoServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	prompt := mcpInfra.NewPrompt(
		"openweather_forecast_prompt",
		mcpInfra.WithPromptDescription("This is an OpenWeather API forecast prompt"),
	)
	mcpInfra.AddPrompt(s, prompt, func(ctx context.Context, request mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for OpenWeather API forecast.",
			Messages: []mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: mcpInfra.NewTextContent("You can use this tool to get weather forecasts for any city using the OpenWeather API. The tool requires OPENWEATHER_API_KEY environment variable to be set. Specify city names in the format 'City,CountryCode' (e.g., Tokyo,JP, London,UK)."),
				},
			},
		}, nil
	})
	return s
}

// createOpenWeatherMapServer はOpenWeather API MCPサーバーを作成します
func createOpenWeatherMapServer() *mcpInfraUsecases.MCPServer {
	s := mcpInfra.NewMCPServer(
		"OpenWeather Map",
		"1.0.0",
		mcpInfra.WithResourceCapabilities(true, true),
		mcpInfra.WithPromptCapabilities(true),
		mcpInfra.WithLogging(),
	)
	s = setOpenWeatherMapServer(s)
	s = addPromptIntoServer(s)
	return s
}

// BuildOpenWeatherMapServer はOpenWeather API MCPサーバーを構築して実行します
func BuildOpenWeatherMapServer() {
	s := createOpenWeatherMapServer()
	if err := mcpInfra.ServeStdio(s); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
