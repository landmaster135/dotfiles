package github

import (
	"context"
	"fmt"

	usecases "github.com/landmaster135/devbox/internal/github/usecases"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/usecases"
)

type GithubHandler struct {
	Token string
}

func NewGithubHandler(token string) *GithubHandler {
	return &GithubHandler{
		Token: token,
	}
}

// handleToSearchCode はGitHub全体でコードを検索して、結果をJSON形式で返します
func (h *GithubHandler) handleToSearchCode(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	query, err := request.RequireString("query")
	if err != nil {
		return nil, err
	}

	// 数値オプションパラメータを取得
	page := request.GetInt("page", 1)
	perPage := request.GetInt("per_page", 30)

	// GitHubSearchServiceを初期化
	service, err := usecases.NewGitHubSearchService(h.Token)
	if err != nil {
		return nil, fmt.Errorf("GitHubSearchServiceの初期化に失敗しました: %v", err)
	}
	result, err := service.HandleToSearchCode(query, page, perPage)
	if err != nil {
		return nil, fmt.Errorf("GitHub検索に失敗しました: %v", err)
	}

	return returnJSONResult(result)
}

// setGitHubGlobalServer は受け取ったMCPサーバにGitHubグローバル検索用のツールを付与して、そのMCPサーバを返します。
func setGitHubGlobalServer(token string, s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	// ツール1: コード検索
	searchCodeTool := mcpInfra.NewTool("search_code",
		mcpInfra.WithDescription("Search for code across GitHub repositories"),
		mcpInfra.WithString("query",
			mcpInfra.Required(),
			mcpInfra.Description("Search query. For example: 'addClass in:file language:js repo:jquery/jquery'"),
		),
		mcpInfra.WithNumber("page",
			mcpInfra.Description("Page number (default: 1)"),
		),
		mcpInfra.WithNumber("per_page",
			mcpInfra.Description("Results per page (default: 30, max: 100)"),
		),
	)

	// トークンを使用したハンドラーを作成
	h := NewGithubHandler(token)
	mcpInfra.AddTool(s, searchCodeTool, h.handleToSearchCode)

	return s
}
