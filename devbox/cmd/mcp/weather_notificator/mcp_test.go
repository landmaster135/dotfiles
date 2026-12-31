package weather_notificator

import (
	"context"
	"testing"

	mcpTest "github.com/landmaster135/devbox/internal/mcp_infra_official/infrastructures/testutil"
	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
)

func TestWeatherNotificator_NoAPIKey(t *testing.T) {
	t.Setenv("OPENWEATHER_API_KEY", "")
	ctx := context.Background()
	s, err := createWeatherNotificatorServer()
	if err != nil {
		t.Fatal(err)
	}
	cs := mcpTest.Connect(t, ctx, s)
	result, err := cs.CallTool(ctx, &mcpInfraUsecases.CallToolParams{Name: "send_weather_notification", Arguments: map[string]any{"city": "Tokyo", "max_days": 1}})
	if err != nil || result == nil || !result.IsError {
		t.Fatalf("result: %#v, %v", result, err)
	}
}
