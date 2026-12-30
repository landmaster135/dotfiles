package web_clipper

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
	webClipperConfig "github.com/landmaster135/devbox/internal/web_clipper/config"
	webClipperUsecases "github.com/landmaster135/devbox/internal/web_clipper/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Official()

func createConfigFromRequest(request *mcpInfraUsecases.CallToolRequest) (*webClipperConfig.Config, error) {
	var args struct {
		TargetTitle        *string `json:"target_title"`
		TargetURL          *string `json:"target_url"`
		OutFilePath        *string `json:"out_file_path"`
		TopHeadingLevel    *int    `json:"top_heading_level"`
		SrcMarkdownContent string  `json:"src_markdown_content"`
		SrcMarkdownFile    string  `json:"src_markdown_file"`
	}
	if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
		return nil, err
	}
	if args.TargetTitle == nil {
		return nil, fmt.Errorf("required argument %q not found", "target_title")
	}
	if args.TargetURL == nil {
		return nil, fmt.Errorf("required argument %q not found", "target_url")
	}
	if args.OutFilePath == nil {
		return nil, fmt.Errorf("required argument %q not found", "out_file_path")
	}
	if args.TopHeadingLevel == nil {
		return nil, fmt.Errorf("required argument %q not found", "top_heading_level")
	}
	cfg, err := webClipperConfig.NewConfig(
		webClipperConfig.OperationPatchMarkdown,
		*args.TargetTitle, *args.TargetURL,
		args.SrcMarkdownContent, args.SrcMarkdownFile,
		*args.OutFilePath, *args.TopHeadingLevel,
		"", "", -1, 2, false, false, false, false, false,
	)
	if err != nil {
		return nil, fmt.Errorf("MCPリクエストの検証に失敗しました: %w", err)
	}
	return cfg, nil
}

func handlePatchMarkdown(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	cfg, err := createConfigFromRequest(request)
	if err != nil {
		return nil, err
	}
	result, err := webClipperUsecases.NewService(nil).PatchMarkdown(cfg.TargetTitle, cfg.TargetURL, cfg.SrcMarkdownContent, cfg.SrcMarkdownFile, cfg.OutFilePath, cfg.TopHeadingLevel)
	if err != nil {
		return nil, fmt.Errorf("MarkdownへのWeb記事リンク挿入に失敗しました: %w", err)
	}
	return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: result}}}, nil
}

func addPromptIntoServer(s *mcpInfraUsecases.Server) *mcpInfraUsecases.Server {
	mcpInfra.AddPrompt(s, &mcpInfraUsecases.Prompt{
		Name:        "web_clipper_prompt",
		Description: "Prompt for the web clipper tool.",
	}, func(context.Context, *mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for web clipping markdown patch.",
			Messages: []*mcpInfraUsecases.PromptMessage{{
				Role:    mcpInfraUsecases.RoleAssistant,
				Content: &mcpInfraUsecases.TextContent{Text: "You can patch markdown by inserting a web article link under a specific heading level."},
			}},
		}, nil
	})
	return s
}

func createWebClipperServer() (*mcpInfraUsecases.Server, error) {
	s := mcpInfra.NewServer("Web Clipper", "1.0.0")
	tool := mcpInfra.NewTool(
		"patch_markdown",
		"Patch markdown with a web article link for summary documents",
		mcpInfraUsecases.Property{
			Name:        "target_title",
			Type:        "string",
			Required:    true,
			Description: "The article title for the markdown link",
		},
		mcpInfraUsecases.Property{
			Name:        "target_url",
			Type:        "string",
			Required:    true,
			Description: "The article URL for the markdown link",
		},
		mcpInfraUsecases.Property{
			Name:        "src_markdown_content",
			Type:        "string",
			Description: "Source markdown content. Cannot be specified with src_markdown_file",
		},
		mcpInfraUsecases.Property{
			Name:        "src_markdown_file",
			Type:        "string",
			Description: "Source markdown file path. Cannot be specified with src_markdown_content",
		},
		mcpInfraUsecases.Property{
			Name:        "out_file_path",
			Type:        "string",
			Required:    true,
			Description: "Output markdown file path",
		},
		mcpInfraUsecases.Property{
			Name:        "top_heading_level",
			Type:        "integer",
			Required:    true,
			Description: "Heading level (>=1) where the link line is inserted below the first heading",
		},
	)
	if err := mcpInfra.AddTool(s, tool, handlePatchMarkdown); err != nil {
		return nil, err
	}
	return addPromptIntoServer(s), nil
}

func BuildWebClipperServer() {
	s, err := createWebClipperServer()
	if err == nil {
		err = mcpInfra.Run(context.Background(), s)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
