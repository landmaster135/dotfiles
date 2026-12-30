package duckduckgo_search

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/landmaster135/devbox/internal/duckduckgo_search/usecases"
	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Official()

func handleWebSearch(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	args := struct {
		Query string `json:"query"`
		Count int    `json:"count"`
	}{Count: 10}
	if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
		return nil, err
	}
	result, err := usecases.NewDuckDuckGoSearchService().HandleWebSearch(args.Query, args.Count)
	if err != nil {
		return nil, fmt.Errorf("web検索に失敗しました: %w", err)
	}
	return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: result}}}, nil
}

func handleInstantSearch(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	var args struct {
		Query string `json:"query"`
	}
	if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
		return nil, err
	}
	result, err := usecases.NewDuckDuckGoSearchService().HandleInstantSearch(args.Query)
	if err != nil {
		return nil, fmt.Errorf("instant answer検索に失敗しました: %w", err)
	}
	return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: result}}}, nil
}

func createDuckDuckGoSearchServer() (*mcpInfraUsecases.Server, error) {
	s := mcpInfra.NewServer("DuckDuckGo Search", "1.0.0")
	tools := []struct {
		tool    *mcpInfraUsecases.Tool
		handler mcpInfraUsecases.ToolHandler
	}{
		{mcpInfra.NewTool(
			"duckduckgo_web_search",
			"Performs a web search using DuckDuckGo search engine, focusing on privacy and unbiased "+
				"results. Returns organic search results without tracking or personalization. Maximum 20 "+
				"results per request.",
			mcpInfraUsecases.Property{
				Name:        "query",
				Type:        "string",
				Required:    true,
				Description: "Search query (any keywords you would use in DuckDuckGo search)",
			},
			mcpInfraUsecases.Property{
				Name:        "count",
				Type:        "integer",
				Description: "Number of results (1-20, default 10)",
			},
		), handleWebSearch},
		{mcpInfra.NewTool(
			"duckduckgo_instant_search",
			"Performs an instant answer search using DuckDuckGo's Instant Answer API. Best for quick "+
				"facts, definitions, calculations, and direct answers. Returns structured information "+
				"including abstracts, definitions, and related topics.",
			mcpInfraUsecases.Property{
				Name:        "query",
				Type:        "string",
				Required:    true,
				Description: "Search query for instant answers (e.g., 'weather Tokyo', 'what is Python', '2+2')",
			},
		), handleInstantSearch},
	}
	for _, entry := range tools {
		if err := mcpInfra.AddTool(s, entry.tool, entry.handler); err != nil {
			return nil, err
		}
	}
	mcpInfra.AddPrompt(s, &mcpInfraUsecases.Prompt{
		Name:        "system_prompt_01",
		Description: "This is a DuckDuckGo search engine prompt",
	}, func(context.Context, *mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for DuckDuckGo search engine.",
			Messages: []*mcpInfraUsecases.PromptMessage{{
				Role:    mcpInfraUsecases.RoleAssistant,
				Content: &mcpInfraUsecases.TextContent{Text: "You use this DuckDuckGo search engine well for privacy-focused search results."},
			}},
		}, nil
	})
	return s, nil
}

func BuildDuckDuckGoSearchServer() {
	s, err := createDuckDuckGoSearchServer()
	if err == nil {
		err = mcpInfra.Run(context.Background(), s)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
