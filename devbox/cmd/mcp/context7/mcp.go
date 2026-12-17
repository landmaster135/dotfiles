package context7

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/landmaster135/devbox/internal/context7/domain/models"
	"github.com/landmaster135/devbox/internal/context7/usecases"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Mark3labs()

// #==============================================================#
// ##          Handlers                                          ##
// #==============================================================#

// handleSearchLibrary はライブラリ名を検索してContext7互換IDを取得します
func handleSearchLibrary(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	libraryName, err := request.RequireString("library_name")
	if err != nil {
		return nil, err
	}

	// Context7Serviceを初期化
	service := usecases.NewContext7ServiceWithHTTPClient()

	// ライブラリを検索
	searchResponse, err := service.ResolveLibraryID(libraryName)
	if err != nil {
		return nil, fmt.Errorf("ライブラリ検索に失敗しました: %v", err)
	}

	// 結果をJSON形式で返す
	jsonResult, err := json.Marshal(searchResponse)
	if err != nil {
		return nil, fmt.Errorf("検索結果のJSON変換に失敗しました: %v", err)
	}

	return mcpInfra.NewToolResultText(string(jsonResult)), nil
}

// handleGetLibraryDocs はライブラリIDからドキュメントを取得します
func handleGetLibraryDocs(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	libraryID, err := request.RequireString("library_id")
	if err != nil {
		return nil, err
	}

	// オプションパラメータを取得
	topic := request.GetString("topic", "")
	tokens := request.GetInt("tokens", models.DefaultTokens)

	// Context7Serviceを初期化
	service := usecases.NewContext7ServiceWithHTTPClient()

	// ライブラリIDの形式を検証
	if err := service.ValidateLibraryID(libraryID); err != nil {
		return nil, fmt.Errorf("ライブラリID検証エラー: %v", err)
	}

	// ドキュメントオプションを設定
	options := models.DocOptions{
		Topic:  topic,
		Tokens: int(tokens),
	}

	// デフォルトトークン数を設定
	if options.Tokens <= 0 {
		options.Tokens = models.DefaultTokens
	}

	// ドキュメントを取得
	docs, err := service.GetLibraryDocs(libraryID, options)
	if err != nil {
		return nil, fmt.Errorf("ドキュメント取得に失敗しました: %v", err)
	}

	return mcpInfra.NewToolResultText(docs), nil
}

// #==============================================================#
// ##          Servers                                           ##
// #==============================================================#

// setContext7Server はContext7関連のツールをサーバーに追加します
func setContext7Server(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	// ライブラリ検索ツール
	searchTool := mcpInfra.NewTool(
		"search_library",
		mcpInfra.WithDescription("Context7でライブラリを検索してContext7互換IDを取得します"),
		mcpInfra.WithString("library_name",
			mcpInfra.Required(),
			mcpInfra.Description("検索するライブラリ名（例: react, next.js）"),
		),
	)
	mcpInfra.AddTool(s, searchTool, handleSearchLibrary)

	// ドキュメント取得ツール
	docsTool := mcpInfra.NewTool(
		"get_library_docs",
		mcpInfra.WithDescription("Context7互換ライブラリIDからドキュメントを取得します"),
		mcpInfra.WithString("library_id",
			mcpInfra.Required(),
			mcpInfra.Description("Context7互換ライブラリID（例: /facebook/react）"),
		),
		mcpInfra.WithString("topic",
			mcpInfra.Description("特定のトピックに焦点を当てる（例: hooks, routing）"),
		),
		mcpInfra.WithNumber("tokens",
			mcpInfra.Description("取得する最大トークン数（デフォルト: 10000）"),
		),
	)
	mcpInfra.AddTool(s, docsTool, handleGetLibraryDocs)

	return s
}

// addPromptIntoServer はContext7用のプロンプトをサーバーに追加します
func addPromptIntoServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	prompt := mcpInfra.NewPrompt(
		"context7_system_prompt",
		mcpInfra.WithPromptDescription("Context7ライブラリドキュメント取得用のシステムプロンプト"),
	)
	mcpInfra.AddPrompt(s, prompt, func(ctx context.Context, request mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "Context7を使用してライブラリドキュメントを効果的に取得するためのシステムプロンプト",
			Messages: []mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: mcpInfra.NewTextContent("Context7を使用して最新のライブラリドキュメントを取得し、開発者に有用な情報を提供します。まずライブラリを検索してIDを取得し、その後ドキュメントを取得してください。"),
				},
			},
		}, nil
	})
	return s
}

// createContext7Server はContext7用のMCPサーバーを作成します
func createContext7Server() *mcpInfraUsecases.MCPServer {
	s := mcpInfra.NewMCPServer(
		"Context7 Library Documentation",
		"1.0.0",
		mcpInfra.WithResourceCapabilities(true, true),
		mcpInfra.WithPromptCapabilities(true),
		mcpInfra.WithLogging(),
	)
	s = setContext7Server(s)
	s = addPromptIntoServer(s)
	return s
}

// BuildContext7Server はContext7用のMCPサーバーを起動します
func BuildContext7Server() {
	s := createContext7Server()
	if err := mcpInfra.ServeStdio(s); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
