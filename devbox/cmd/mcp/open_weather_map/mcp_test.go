package open_weather_map

import (
	"context"
	"testing"

	mcpTest "github.com/landmaster135/devbox/internal/mcp_infra_official/infrastructures/testutil"
	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
)

func TestOpenWeatherServer_NoAPIKey(t *testing.T) {
	t.Setenv("OPENWEATHER_API_KEY", "")
	ctx := context.Background()
	s, err := createOpenWeatherMapServer()
	if err != nil {
		t.Fatal(err)
	}
	cs := mcpTest.Connect(t, ctx, s)
	result, err := cs.CallTool(ctx, &mcpInfraUsecases.CallToolParams{Name: "get_weather_forecast", Arguments: map[string]any{"city": "Tokyo,JP", "max_days": 1}})
	if err != nil || result == nil || !result.IsError {
		t.Fatalf("result: %#v, %v", result, err)
	}
}
