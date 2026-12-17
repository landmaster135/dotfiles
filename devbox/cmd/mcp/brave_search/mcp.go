package brave_search

import (
	"context"
	"fmt"
	"os"

	usecases "github.com/landmaster135/devbox/internal/brave_search/usecases"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Mark3labs()

// #==============================================================#
// ##          Handlers                                          ##
// #==============================================================#
func handleWebSearch(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	// 引数の取得
	query, err := request.RequireString("query")
	if err != nil {
		return nil, err
	}

	// オプションパラメータの取得
	count := request.GetInt("count", 10)
	offset := request.GetInt("offset", 0)

	// BraveSearchServiceを初期化
	service := usecases.NewBraveSearchService()
	result, err := service.HandleWebSearch(query, count, offset)
	if err != nil {
		return nil, fmt.Errorf("web検索に失敗しました: %v", err)
	}

	return mcpInfra.NewToolResultText(result), nil
}

func handleLocalSearch(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	// 引数の取得
	query, err := request.RequireString("query")
	if err != nil {
		return nil, err
	}

	// オプションパラメータの取得
	count := request.GetInt("count", 5)

	// BraveSearchServiceを初期化
	service := usecases.NewBraveSearchService()
	result, err := service.HandleLocalSearch(query, count)
	if err != nil {
		return nil, fmt.Errorf("ローカル検索に失敗しました: %v", err)
	}

	return mcpInfra.NewToolResultText(result), nil
}

// #==============================================================#
// ##          Servers                                           ##
// #==============================================================#
func setBraveWebSearchServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	// Web検索ツールの定義
	webSearchTool := mcpInfra.NewTool("brave_web_search",
		mcpInfra.WithDescription("Performs a web search using the Brave Search API, ideal for general queries, news, articles, and online content. "+
			"Use this for broad information gathering, recent events, or when you need diverse web sources. "+
			"Supports pagination, content filtering, and freshness controls. "+
			"Maximum 20 results per request, with offset for pagination."),
		mcpInfra.WithString("query",
			mcpInfra.Required(),
			mcpInfra.Description("Search query (max 400 chars, 50 words)"),
		),
		mcpInfra.WithNumber("count",
			mcpInfra.Description("Number of results (1-20, default 10)"),
		),
		mcpInfra.WithNumber("offset",
			mcpInfra.Description("Pagination offset (max 9, default 0)"),
		),
	)
	mcpInfra.AddTool(s, webSearchTool, handleWebSearch)

	return s
}

func setBraveLocalSearchServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	// ローカル検索ツールの定義
	localSearchTool := mcpInfra.NewTool("brave_local_search",
		mcpInfra.WithDescription("Searches for local businesses and places using Brave's Local Search API. "+
			"Best for queries related to physical locations, businesses, restaurants, services, etc. "+
			"Returns detailed information including:\n"+
			"- Business names and addresses\n"+
			"- Ratings and review counts\n"+
			"- Phone numbers and opening hours\n"+
			"Use this when the query implies 'near me' or mentions specific locations. "+
			"Automatically falls back to web search if no local results are found."),
		mcpInfra.WithString("query",
			mcpInfra.Required(),
			mcpInfra.Description("Local search query (e.g. 'pizza near Central Park')"),
		),
		mcpInfra.WithNumber("count",
			mcpInfra.Description("Number of results (1-20, default 5)"),
		),
	)
	mcpInfra.AddTool(s, localSearchTool, handleLocalSearch)

	return s
}

func addPromptIntoServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	prompt := mcpInfra.NewPrompt("system_prompt_01",
		mcpInfra.WithPromptDescription("This is a search engine prompt"),
	)
	mcpInfra.AddPrompt(s, prompt, func(ctx context.Context, request mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for search engine.",
			Messages: []mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: mcpInfra.NewTextContent("You use this search engine well."),
				},
			},
		}, nil
	})
	return s
}

func createBraveSearchServer() *mcpInfraUsecases.MCPServer {
	s := mcpInfra.NewMCPServer(
		"Brave Search",
		"1.0.0",
		mcpInfra.WithResourceCapabilities(true, true),
		mcpInfra.WithPromptCapabilities(true),
		mcpInfra.WithLogging(),
	)
	s = setBraveWebSearchServer(s)
	s = setBraveLocalSearchServer(s)
	s = addPromptIntoServer(s)
	return s
}

// MCPサーバを構築する関数
func BuildBraveSearchServer() {
	// APIキーのチェック
	apiKey := os.Getenv("BRAVE_API_KEY")
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "Error: BRAVE_API_KEY environment variable is required")
		os.Exit(1)
	}

	s := createBraveSearchServer()
	if err := mcpInfra.ServeStdio(s); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
