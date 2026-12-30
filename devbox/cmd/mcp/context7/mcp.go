package context7

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/landmaster135/devbox/internal/context7/domain/models"
	"github.com/landmaster135/devbox/internal/context7/usecases"
	"github.com/landmaster135/devbox/internal/mcp_infra_official/infrastructures/official"
	mcpinfra "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var mcpInfra = mcpinfra.NewService(nil).Official()

func handleSearchLibrary(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		LibraryName string `json:"library_name"`
	}
	if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
		return nil, err
	}
	response, err := usecases.NewContext7ServiceWithHTTPClient().ResolveLibraryID(args.LibraryName)
	if err != nil {
		return nil, fmt.Errorf("ライブラリ検索に失敗しました: %w", err)
	}
	result, err := json.Marshal(response)
	if err != nil {
		return nil, fmt.Errorf("検索結果のJSON変換に失敗しました: %w", err)
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(result)}}}, nil
}

func handleGetLibraryDocs(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := struct {
		LibraryID string `json:"library_id"`
		Topic     string `json:"topic"`
		Tokens    int    `json:"tokens"`
	}{Tokens: models.DefaultTokens}
	if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
		return nil, err
	}
	service := usecases.NewContext7ServiceWithHTTPClient()
	if err := service.ValidateLibraryID(args.LibraryID); err != nil {
		return nil, fmt.Errorf("ライブラリID検証エラー: %w", err)
	}
	if args.Tokens <= 0 {
		args.Tokens = models.DefaultTokens
	}
	docs, err := service.GetLibraryDocs(args.LibraryID, models.DocOptions{Topic: args.Topic, Tokens: args.Tokens})
	if err != nil {
		return nil, fmt.Errorf("ドキュメント取得に失敗しました: %w", err)
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: docs}}}, nil
}

func createContext7Server() (*mcp.Server, error) {
	s := mcpInfra.NewServer("Context7 Library Documentation", "1.0.0")
	tools := []struct {
		tool    *mcp.Tool
		handler mcp.ToolHandler
	}{
		{official.NewTool("search_library", "Context7でライブラリを検索してContext7互換IDを取得します",
			official.Property{Name: "library_name", Type: "string", Required: true, Description: "検索するライブラリ名（例: react, next.js）"}), handleSearchLibrary},
		{official.NewTool("get_library_docs", "Context7互換ライブラリIDからドキュメントを取得します",
			official.Property{Name: "library_id", Type: "string", Required: true, Description: "Context7互換ライブラリID（例: /facebook/react）"},
			official.Property{Name: "topic", Type: "string", Description: "特定のトピックに焦点を当てる（例: hooks, routing）"},
			official.Property{Name: "tokens", Type: "integer", Description: "取得する最大トークン数（デフォルト: 10000）"}), handleGetLibraryDocs},
	}
	for _, entry := range tools {
		if err := mcpInfra.AddTool(s, entry.tool, entry.handler); err != nil {
			return nil, err
		}
	}
	mcpInfra.AddPrompt(s, &mcp.Prompt{Name: "context7_system_prompt", Description: "Context7ライブラリドキュメント取得用のシステムプロンプト"}, func(context.Context, *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		return &mcp.GetPromptResult{Description: "Context7を使用してライブラリドキュメントを効果的に取得するためのシステムプロンプト", Messages: []*mcp.PromptMessage{{Role: mcpinfra.RoleAssistant, Content: &mcp.TextContent{Text: "Context7を使用して最新のライブラリドキュメントを取得し、開発者に有用な情報を提供します。まずライブラリを検索してIDを取得し、その後ドキュメントを取得してください。"}}}}, nil
	})
	return s, nil
}

func BuildContext7Server() {
	s, err := createContext7Server()
	if err == nil {
		err = mcpInfra.Run(context.Background(), s)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
