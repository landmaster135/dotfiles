package github

import (
	"context"
	"fmt"

	usecases "github.com/landmaster135/devbox/internal/github/usecases"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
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
func (h *GithubHandler) handleToSearchCode(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	query, err := requiredString(request, "query")
	if err != nil {
		return nil, err
	}

	// 数値オプションパラメータを取得
	page := getInt(request, "page", 1)
	perPage := getInt(request, "per_page", 30)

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
func setGitHubGlobalServer(token string, s *mcpInfraUsecases.Server) (*mcpInfraUsecases.Server, error) {
	// ツール1: コード検索
	searchCodeTool := mcpInfra.NewTool(
		"search_code",
		"Search for code across GitHub repositories",
		mcpInfraUsecases.Property{
			Name:        "query",
			Type:        "string",
			Required:    true,
			Description: "Search query. For example: 'addClass in:file language:js repo:jquery/jquery'",
		},
		mcpInfraUsecases.Property{
			Name:        "page",
			Type:        "integer",
			Required:    false,
			Description: "Page number (default: 1)",
		},
		mcpInfraUsecases.Property{
			Name:        "per_page",
			Type:        "integer",
			Required:    false,
			Description: "Results per page (default: 30, max: 100)",
		},
	)

	// トークンを使用したハンドラーを作成
	h := NewGithubHandler(token)
	if err := mcpInfra.AddTool(s, searchCodeTool, h.handleToSearchCode); err != nil {
		return nil, err
	}

	return s, nil
}
