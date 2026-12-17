package notion_sync

import (
	"context"
	"fmt"
	"os"

	config "github.com/landmaster135/devbox/internal/notion_sync/config"
	usecases "github.com/landmaster135/devbox/internal/notion_sync/usecases"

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
func createConfigFromEnv(envProvider EnvironmentProvider, operation, conID, pageID, markdownContent string, toggleH1, toggleH2, toggleH3 bool) (*config.Config, error) {
	token := envProvider.GetEnv("NOTION_INTEGRATION_TOKEN")
	if token == "" {
		return nil, fmt.Errorf("環境変数NOTION_INTEGRATION_TOKENが設定されていません")
	}

	endpointURL := envProvider.GetEnv("NOTION_ENDPOINT_URL")
	if endpointURL == "" {
		return nil, fmt.Errorf("環境変数NOTION_ENDPOINT_URLが設定されていません")
	}

	// WebClip用のパラメータは空文字列で初期化（MCPでは現在patch操作のみサポート）
	date := ""
	title := ""
	url := ""

	return config.NewConfig(operation, token, conID, pageID, markdownContent, endpointURL, date, title, url, toggleH1, toggleH2, toggleH3)
}

// createConfigFromEnvForWebClip はWebClip用の環境変数とパラメータから設定を作成する
func createConfigFromEnvForWebClip(envProvider EnvironmentProvider, operation, markdownContent, date, title, url string, toggleH1, toggleH2, toggleH3 bool) (*config.Config, error) {
	token := envProvider.GetEnv("NOTION_INTEGRATION_TOKEN")
	if token == "" {
		return nil, fmt.Errorf("環境変数NOTION_INTEGRATION_TOKENが設定されていません")
	}

	endpointURL := envProvider.GetEnv("NOTION_ENDPOINT_URL_TO_PATCH_WEB_CLIP")
	if endpointURL == "" {
		return nil, fmt.Errorf("環境変数NOTION_ENDPOINT_URL_TO_PATCH_WEB_CLIPが設定されていません")
	}

	// WebClip操作ではconIDとpageIDは使用しない
	conID := ""
	pageID := ""

	return config.NewConfig(operation, token, conID, pageID, markdownContent, endpointURL, date, title, url, toggleH1, toggleH2, toggleH3)
}

// #==============================================================#
// ##          Handlers                                          ##
// #==============================================================#

// handlePatchPage はNotionページにMarkdownコンテンツをパッチするハンドラー
func handlePatchPage(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	// パラメータを取得
	markdownContent, err := request.RequireString("markdown_content")
	if err != nil {
		return nil, err
	}

	// オプションパラメータを取得
	conID := request.GetString("con_id", "")
	pageID := request.GetString("page_id", "")
	toggleH1 := request.GetBool("toggle_h1", false)
	toggleH2 := request.GetBool("toggle_h2", false)
	toggleH3 := request.GetBool("toggle_h3", false)

	// 環境変数プロバイダーを作成
	envProvider := &StandardEnvironmentProvider{}

	// patch_pageツールでは常にpatch操作を使用
	operation := "patch"

	// 設定を作成
	cfg, err := createConfigFromEnv(envProvider, operation, conID, pageID, markdownContent, toggleH1, toggleH2, toggleH3)
	if err != nil {
		return nil, fmt.Errorf("設定の作成に失敗しました: %v", err)
	}

	// NotionSyncServiceを初期化
	service := usecases.NewNotionSyncService()

	// Notion同期を実行
	result, err := service.HandleNotionSync(cfg)
	if err != nil {
		return nil, fmt.Errorf("notion同期に失敗しました: %v", err)
	}

	return mcpInfra.NewToolResultText(result), nil
}

// handlePatchPageWithWebClip はWebクリップ記事を日次ページに追加するハンドラー
func handlePatchPageWithWebClip(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	// 必須パラメータを取得
	markdownContent, err := request.RequireString("markdown_content")
	if err != nil {
		return nil, err
	}

	title, err := request.RequireString("title")
	if err != nil {
		return nil, err
	}

	url, err := request.RequireString("url")
	if err != nil {
		return nil, err
	}

	// オプションパラメータを取得
	date := request.GetString("date", "")
	toggleH1 := request.GetBool("toggle_h1", false)
	toggleH2 := request.GetBool("toggle_h2", false)
	toggleH3 := request.GetBool("toggle_h3", false)

	// 環境変数プロバイダーを作成
	envProvider := &StandardEnvironmentProvider{}

	// patch_page_with_web_clipツールでは常にpatch-web-clip操作を使用
	operation := "patch-web-clip"

	// 設定を作成
	cfg, err := createConfigFromEnvForWebClip(envProvider, operation, markdownContent, date, title, url, toggleH1, toggleH2, toggleH3)
	if err != nil {
		return nil, fmt.Errorf("設定の作成に失敗しました: %v", err)
	}

	// NotionSyncServiceを初期化
	service := usecases.NewNotionSyncService()

	// Notion同期を実行
	result, err := service.HandleNotionSync(cfg)
	if err != nil {
		return nil, fmt.Errorf("notion同期に失敗しました: %v", err)
	}

	return mcpInfra.NewToolResultText(result), nil
}

// #==============================================================#
// ##          Servers                                           ##
// #==============================================================#

// setNotionSyncServer はNotion同期ツールを提供するMCPサーバを設定します
func setNotionSyncServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	// 既存のpatch_pageツール
	patchPageTool := mcpInfra.NewTool(
		"patch_page",
		mcpInfra.WithDescription("Patch Markdown content into Notion page"),
		mcpInfra.WithString(
			"con_id",
			mcpInfra.Description("con_id (excludes page_id)"),
		),
		mcpInfra.WithString(
			"page_id",
			mcpInfra.Description("page_id (excludes con_id)"),
		),
		mcpInfra.WithString(
			"markdown_content",
			mcpInfra.Required(),
			mcpInfra.Description("Markdown content"),
		),
		mcpInfra.WithBoolean(
			"toggle_h1",
			mcpInfra.Description("Toggles heading1 or not"),
		),
		mcpInfra.WithBoolean(
			"toggle_h2",
			mcpInfra.Description("Toggles heading2 or not"),
		),
		mcpInfra.WithBoolean(
			"toggle_h3",
			mcpInfra.Description("Toggles heading3 or not"),
		),
	)
	mcpInfra.AddTool(s, patchPageTool, handlePatchPage)

	// 新しいpatch_page_with_web_clipツール
	patchPageWithWebClipTool := mcpInfra.NewTool(
		"patch_page_with_web_clip",
		mcpInfra.WithDescription("Patch web clip article into Notion daily page"),
		mcpInfra.WithString(
			"markdown_content",
			mcpInfra.Required(),
			mcpInfra.Description("Markdown content"),
		),
		mcpInfra.WithString(
			"title",
			mcpInfra.Required(),
			mcpInfra.Description("Article title"),
		),
		mcpInfra.WithString(
			"url",
			mcpInfra.Required(),
			mcpInfra.Description("Article URL"),
		),
		mcpInfra.WithString(
			"date",
			mcpInfra.Description("Target date (YYYYMMDD format, optional)"),
		),
		mcpInfra.WithBoolean(
			"toggle_h1",
			mcpInfra.Description("Toggles heading1 or not"),
		),
		mcpInfra.WithBoolean(
			"toggle_h2",
			mcpInfra.Description("Toggles heading2 or not"),
		),
		mcpInfra.WithBoolean(
			"toggle_h3",
			mcpInfra.Description("Toggles heading3 or not"),
		),
	)
	mcpInfra.AddTool(s, patchPageWithWebClipTool, handlePatchPageWithWebClip)

	return s
}

// addPromptIntoServer はプロンプトをサーバーに追加します
func addPromptIntoServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	prompt := mcpInfra.NewPrompt(
		"notion_sync_prompt",
		mcpInfra.WithPromptDescription("This is a Notion synchronization prompt"),
	)
	mcpInfra.AddPrompt(s, prompt, func(ctx context.Context, request mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for Notion synchronization.",
			Messages: []mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: mcpInfra.NewTextContent("You can use this tool to synchronize Markdown content with Notion pages."),
				},
			},
		}, nil
	})
	return s
}

// createNotionSyncServer はNotion同期MCPサーバーを作成します
func createNotionSyncServer() *mcpInfraUsecases.MCPServer {
	s := mcpInfra.NewMCPServer(
		"Notion Sync",
		"1.0.0",
		mcpInfra.WithResourceCapabilities(true, true),
		mcpInfra.WithPromptCapabilities(true),
		mcpInfra.WithLogging(),
	)
	s = setNotionSyncServer(s)
	s = addPromptIntoServer(s)
	return s
}

// BuildNotionSyncServer はNotion同期MCPサーバーを構築して実行します
func BuildNotionSyncServer() {
	s := createNotionSyncServer()
	if err := mcpInfra.ServeStdio(s); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
