package duckduckgo_search

import (
	"context"
	"fmt"
	"os"

	usecases "github.com/landmaster135/devbox/internal/duckduckgo_search/usecases"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Mark3labs()

// #==============================================================#
// ##          Handlers                                          ##
// #==============================================================#

// handleWebSearch はWeb検索のMCPハンドラーです
func handleWebSearch(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	// 引数の取得
	query, err := request.RequireString("query")
	if err != nil {
		return nil, err
	}

	// オプションパラメータの取得
	count := request.GetInt("count", 10)

	// DuckDuckGoSearchServiceを初期化
	service := usecases.NewDuckDuckGoSearchService()
	result, err := service.HandleWebSearch(query, count)
	if err != nil {
		return nil, fmt.Errorf("web検索に失敗しました: %v", err)
	}

	return mcpInfra.NewToolResultText(result), nil
}

// handleInstantSearch はInstant Answer検索のMCPハンドラーです
func handleInstantSearch(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	// 引数の取得
	query, err := request.RequireString("query")
	if err != nil {
		return nil, err
	}

	// DuckDuckGoSearchServiceを初期化
	service := usecases.NewDuckDuckGoSearchService()
	result, err := service.HandleInstantSearch(query)
	if err != nil {
		return nil, fmt.Errorf("instant answer検索に失敗しました: %v", err)
	}

	return mcpInfra.NewToolResultText(result), nil
}

func addPromptIntoServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	prompt := mcpInfra.NewPrompt("system_prompt_01",
		mcpInfra.WithPromptDescription("This is a DuckDuckGo search engine prompt"),
	)
	mcpInfra.AddPrompt(s, prompt, func(ctx context.Context, request mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for DuckDuckGo search engine.",
			Messages: []mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: mcpInfra.NewTextContent("You use this DuckDuckGo search engine well for privacy-focused search results."),
				},
			},
		}, nil
	})
	return s
}

// MCPサーバを構築する関数
func BuildDuckDuckGoSearchServer() {
	// サーバの作成
	s := mcpInfra.NewMCPServer(
		"DuckDuckGo Search",
		"1.0.0",
		mcpInfra.WithResourceCapabilities(true, true),
		mcpInfra.WithPromptCapabilities(true),
		mcpInfra.WithLogging(),
	)

	// Web検索ツールの定義
	webSearchTool := mcpInfra.NewTool("duckduckgo_web_search",
		mcpInfra.WithDescription("Performs a web search using DuckDuckGo search engine, focusing on privacy and unbiased results. "+
			"Use this for general information gathering, news, articles, and online content when you need privacy-focused search results. "+
			"Returns organic search results without tracking or personalization. "+
			"Maximum 20 results per request."),
		mcpInfra.WithString("query",
			mcpInfra.Required(),
			mcpInfra.Description("Search query (any keywords you would use in DuckDuckGo search)"),
		),
		mcpInfra.WithNumber("count",
			mcpInfra.Description("Number of results (1-20, default 10)"),
		),
	)

	// Instant Answer検索ツールの定義
	instantSearchTool := mcpInfra.NewTool("duckduckgo_instant_search",
		mcpInfra.WithDescription("Performs an instant answer search using DuckDuckGo's Instant Answer API. "+
			"Best for quick facts, definitions, calculations, and direct answers. "+
			"Returns structured information including abstracts, definitions, and related topics. "+
			"Use this when you need immediate factual information rather than web page results."),
		mcpInfra.WithString("query",
			mcpInfra.Required(),
			mcpInfra.Description("Search query for instant answers (e.g., 'weather Tokyo', 'what is Python', '2+2')"),
		),
	)

	// Web検索ツールのハンドラ
	mcpInfra.AddTool(s, webSearchTool, handleWebSearch)

	// Instant Answer検索ツールのハンドラ
	mcpInfra.AddTool(s, instantSearchTool, handleInstantSearch)

	// プロンプト
	s = addPromptIntoServer(s)

	// サーバの起動
	if err := mcpInfra.ServeStdio(s); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
