package notion_sync

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
	"github.com/landmaster135/devbox/internal/notion_sync/config"
	usecases "github.com/landmaster135/devbox/internal/notion_sync/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Official()

type EnvironmentProvider interface{ GetEnv(string) string }
type StandardEnvironmentProvider struct{}

func (*StandardEnvironmentProvider) GetEnv(key string) string { return os.Getenv(key) }

func createConfigFromEnv(env EnvironmentProvider, operation, conID, pageID, markdownContent string, toggleH1, toggleH2, toggleH3 bool) (*config.Config, error) {
	token, endpoint := env.GetEnv("NOTION_INTEGRATION_TOKEN"), env.GetEnv("NOTION_ENDPOINT_URL")
	if token == "" {
		return nil, fmt.Errorf("環境変数NOTION_INTEGRATION_TOKENが設定されていません")
	}
	if endpoint == "" {
		return nil, fmt.Errorf("環境変数NOTION_ENDPOINT_URLが設定されていません")
	}
	return config.NewConfig(operation, token, conID, pageID, markdownContent, endpoint, "", "", "", toggleH1, toggleH2, toggleH3)
}

func createConfigFromEnvForWebClip(env EnvironmentProvider, operation, markdownContent, date, title, url string, toggleH1, toggleH2, toggleH3 bool) (*config.Config, error) {
	token, endpoint := env.GetEnv("NOTION_INTEGRATION_TOKEN"), env.GetEnv("NOTION_ENDPOINT_URL_TO_PATCH_WEB_CLIP")
	if token == "" {
		return nil, fmt.Errorf("環境変数NOTION_INTEGRATION_TOKENが設定されていません")
	}
	if endpoint == "" {
		return nil, fmt.Errorf("環境変数NOTION_ENDPOINT_URL_TO_PATCH_WEB_CLIPが設定されていません")
	}
	return config.NewConfig(operation, token, "", "", markdownContent, endpoint, date, title, url, toggleH1, toggleH2, toggleH3)
}

type arguments struct {
	MarkdownContent *string `json:"markdown_content"`
	ConID           string  `json:"con_id"`
	PageID          string  `json:"page_id"`
	Title           *string `json:"title"`
	URL             *string `json:"url"`
	Date            string  `json:"date"`
	ToggleH1        bool    `json:"toggle_h1"`
	ToggleH2        bool    `json:"toggle_h2"`
	ToggleH3        bool    `json:"toggle_h3"`
}

func handlePatchPage(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	var a arguments
	if err := json.Unmarshal(request.Params.Arguments, &a); err != nil {
		return nil, err
	}
	if a.MarkdownContent == nil {
		return nil, fmt.Errorf("required argument %q not found", "markdown_content")
	}
	cfg, err := createConfigFromEnv(&StandardEnvironmentProvider{}, "patch", a.ConID, a.PageID, *a.MarkdownContent, a.ToggleH1, a.ToggleH2, a.ToggleH3)
	if err != nil {
		return nil, fmt.Errorf("設定の作成に失敗しました: %w", err)
	}
	result, err := usecases.NewNotionSyncService().HandleNotionSync(cfg)
	if err != nil {
		return nil, fmt.Errorf("notion同期に失敗しました: %w", err)
	}
	return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: result}}}, nil
}

func handlePatchPageWithWebClip(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	var a arguments
	if err := json.Unmarshal(request.Params.Arguments, &a); err != nil {
		return nil, err
	}
	if a.MarkdownContent == nil || a.Title == nil || a.URL == nil {
		return nil, fmt.Errorf("markdown_content, title and url are required")
	}
	cfg, err := createConfigFromEnvForWebClip(&StandardEnvironmentProvider{}, "patch-web-clip", *a.MarkdownContent, a.Date, *a.Title, *a.URL, a.ToggleH1, a.ToggleH2, a.ToggleH3)
	if err != nil {
		return nil, fmt.Errorf("設定の作成に失敗しました: %w", err)
	}
	result, err := usecases.NewNotionSyncService().HandleNotionSync(cfg)
	if err != nil {
		return nil, fmt.Errorf("notion同期に失敗しました: %w", err)
	}
	return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: result}}}, nil
}

func createNotionSyncServer() (*mcpInfraUsecases.Server, error) {
	s := mcpInfra.NewServer("Notion Sync", "1.0.0")
	toggles := []mcpInfraUsecases.Property{
		{Name: "toggle_h1", Type: "boolean", Description: "Toggles heading1 or not"},
		{Name: "toggle_h2", Type: "boolean", Description: "Toggles heading2 or not"},
		{Name: "toggle_h3", Type: "boolean", Description: "Toggles heading3 or not"},
	}
	patchProps := append([]mcpInfraUsecases.Property{
		{Name: "con_id", Type: "string", Description: "con_id (excludes page_id)"},
		{Name: "page_id", Type: "string", Description: "page_id (excludes con_id)"},
		{Name: "markdown_content", Type: "string", Required: true, Description: "Markdown content"},
	}, toggles...)
	clipProps := append([]mcpInfraUsecases.Property{
		{Name: "markdown_content", Type: "string", Required: true, Description: "Markdown content"},
		{Name: "title", Type: "string", Required: true, Description: "Article title"},
		{Name: "url", Type: "string", Required: true, Description: "Article URL"},
		{Name: "date", Type: "string", Description: "Target date (YYYYMMDD format, optional)"},
	}, toggles...)
	if err := mcpInfra.AddTool(s, mcpInfra.NewTool(
		"patch_page",
		"Patch Markdown content into Notion page",
		patchProps...,
	), handlePatchPage); err != nil {
		return nil, err
	}
	if err := mcpInfra.AddTool(s, mcpInfra.NewTool(
		"patch_page_with_web_clip",
		"Patch web clip article into Notion daily page",
		clipProps...,
	), handlePatchPageWithWebClip); err != nil {
		return nil, err
	}
	mcpInfra.AddPrompt(s, &mcpInfraUsecases.Prompt{
		Name:        "notion_sync_prompt",
		Description: "This is a Notion synchronization prompt",
	}, func(context.Context, *mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for Notion synchronization.",
			Messages: []*mcpInfraUsecases.PromptMessage{{
				Role:    mcpInfraUsecases.RoleAssistant,
				Content: &mcpInfraUsecases.TextContent{Text: "You can use this tool to synchronize Markdown content with Notion pages."},
			}},
		}, nil
	})
	return s, nil
}

func BuildNotionSyncServer() {
	s, err := createNotionSyncServer()
	if err == nil {
		err = mcpInfra.Run(context.Background(), s)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
