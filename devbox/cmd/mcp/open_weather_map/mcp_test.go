package open_weather_map

import (
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestOpenWeatherServer_NoAPIKey(t *testing.T) {
	t.Setenv("OPENWEATHER_API_KEY", "")
	ctx := context.Background()
	s, err := createOpenWeatherMapServer()
	if err != nil {
		t.Fatal(err)
	}
	st, ct := mcp.NewInMemoryTransports()
	ss, err := s.Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	result, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "get_weather_forecast", Arguments: map[string]any{"city": "Tokyo,JP", "max_days": 1}})
	if err != nil || result == nil || !result.IsError {
		t.Fatalf("result: %#v, %v", result, err)
	}
}
