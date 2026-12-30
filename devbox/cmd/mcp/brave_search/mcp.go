package brave_search

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/landmaster135/devbox/internal/brave_search/usecases"
	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Official()

func handleWebSearch(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	args := struct {
		Query  string `json:"query"`
		Count  int    `json:"count"`
		Offset int    `json:"offset"`
	}{Count: 10}
	if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
		return nil, err
	}
	result, err := usecases.NewBraveSearchService().HandleWebSearch(args.Query, args.Count, args.Offset)
	if err != nil {
		return nil, fmt.Errorf("web検索に失敗しました: %w", err)
	}
	return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: result}}}, nil
}

func handleLocalSearch(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	args := struct {
		Query string `json:"query"`
		Count int    `json:"count"`
	}{Count: 5}
	if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
		return nil, err
	}
	result, err := usecases.NewBraveSearchService().HandleLocalSearch(args.Query, args.Count)
	if err != nil {
		return nil, fmt.Errorf("ローカル検索に失敗しました: %w", err)
	}
	return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: result}}}, nil
}

func createBraveSearchServer() (*mcpInfraUsecases.Server, error) {
	s := mcpInfra.NewServer("Brave Search", "1.0.0")
	tools := []struct {
		tool    *mcpInfraUsecases.Tool
		handler mcpInfraUsecases.ToolHandler
	}{
		{mcpInfra.NewTool(
			"brave_web_search",
			"Performs a web search using the Brave Search API, ideal for general queries, news, "+
				"articles, and online content. Use this for broad information gathering, recent events, or "+
				"when you need diverse web sources. Supports pagination, content filtering, and freshness "+
				"controls. Maximum 20 results per request, with offset for pagination.",
			mcpInfraUsecases.Property{
				Name:        "query",
				Type:        "string",
				Required:    true,
				Description: "Search query (max 400 chars, 50 words)",
			},
			mcpInfraUsecases.Property{
				Name:        "count",
				Type:        "integer",
				Description: "Number of results (1-20, default 10)",
			},
			mcpInfraUsecases.Property{
				Name:        "offset",
				Type:        "integer",
				Description: "Pagination offset (max 9, default 0)",
			},
		), handleWebSearch},
		{mcpInfra.NewTool(
			"brave_local_search",
			"Searches for local businesses and places using Brave's Local Search API. Best for queries "+
				"related to physical locations, businesses, restaurants, services, etc. Returns detailed "+
				"information including business names, addresses, ratings, phone numbers and opening "+
				"hours. Automatically falls back to web search if no local results are found.",
			mcpInfraUsecases.Property{
				Name:        "query",
				Type:        "string",
				Required:    true,
				Description: "Local search query (e.g. 'pizza near Central Park')",
			},
			mcpInfraUsecases.Property{
				Name:        "count",
				Type:        "integer",
				Description: "Number of results (1-20, default 5)",
			},
		), handleLocalSearch},
	}
	for _, entry := range tools {
		if err := mcpInfra.AddTool(s, entry.tool, entry.handler); err != nil {
			return nil, err
		}
	}
	mcpInfra.AddPrompt(s, &mcpInfraUsecases.Prompt{
		Name:        "system_prompt_01",
		Description: "This is a search engine prompt",
	}, func(context.Context, *mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for search engine.",
			Messages: []*mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: &mcpInfraUsecases.TextContent{Text: "You use this search engine well."},
				},
			},
		}, nil
	})
	return s, nil
}

func BuildBraveSearchServer() {
	if os.Getenv("BRAVE_API_KEY") == "" {
		fmt.Fprintln(os.Stderr, "Error: BRAVE_API_KEY environment variable is required")
		os.Exit(1)
	}
	s, err := createBraveSearchServer()
	if err == nil {
		err = mcpInfra.Run(context.Background(), s)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
