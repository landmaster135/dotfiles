package weather_notificator

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
	"github.com/landmaster135/devbox/internal/weather_notificator/config"
	"github.com/landmaster135/devbox/internal/weather_notificator/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Official()

type EnvironmentProvider interface{ GetEnv(string) string }
type StandardEnvironmentProvider struct{}

func (*StandardEnvironmentProvider) GetEnv(key string) string { return os.Getenv(key) }

func createConfigFromEnv(env EnvironmentProvider, city string, maxDays int) (*config.Config, error) {
	apiKey := env.GetEnv("OPENWEATHER_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("環境変数OPENWEATHER_API_KEYが設定されていません")
	}
	webhook := env.GetEnv("DISCORD_WEBHOOK_URL")
	if webhook == "" {
		return nil, fmt.Errorf("環境変数DISCORD_WEBHOOK_URLが設定されていません")
	}
	return config.NewConfig(apiKey, city, maxDays, webhook)
}

func handleSendWeatherNotification(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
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
	if err := usecases.NewWeatherNotificatorService().HandleWeatherNotification(cfg.APIKey, cfg.City, cfg.MaxDays, cfg.WebhookURL); err != nil {
		return nil, fmt.Errorf("天気通知の送信に失敗しました: %w", err)
	}
	result := fmt.Sprintf("✅ %sの%d日間天気予報をDiscordに送信しました", cfg.City, cfg.MaxDays)
	return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: result}}}, nil
}

func createWeatherNotificatorServer() (*mcpInfraUsecases.Server, error) {
	s := mcpInfra.NewServer("Weather Notificator", "1.0.0")
	tool := mcpInfra.NewTool(
		"send_weather_notification",
		"Send weather forecast notification to Discord for specified city",
		mcpInfraUsecases.Property{
			Name:        "city",
			Type:        "string",
			Required:    true,
			Description: "City name (e.g., Tokyo, Osaka, New York)",
		},
		mcpInfraUsecases.Property{
			Name:        "max_days",
			Type:        "integer",
			Required:    true,
			Description: "Maximum number of days for forecast (1-5 days)",
		},
	)
	if err := mcpInfra.AddTool(s, tool, handleSendWeatherNotification); err != nil {
		return nil, err
	}
	mcpInfra.AddPrompt(s, &mcpInfraUsecases.Prompt{
		Name:        "weather_notification_prompt",
		Description: "This is a weather notification prompt",
	}, func(context.Context, *mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for weather notification.",
			Messages: []*mcpInfraUsecases.PromptMessage{{
				Role: mcpInfraUsecases.RoleAssistant,
				Content: &mcpInfraUsecases.TextContent{
					Text: "You can use this tool to send weather forecast notifications to Discord. The tool requires OPENWEATHER_API_KEY and DISCORD_WEBHOOK_URL environment variables to be set.",
				},
			}},
		}, nil
	})
	return s, nil
}

func BuildWeatherNotificatorServer() {
	s, err := createWeatherNotificatorServer()
	if err == nil {
		err = mcpInfra.Run(context.Background(), s)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
