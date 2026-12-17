package github

import (
	"context"

	usecases "github.com/landmaster135/devbox/internal/github/usecases"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/usecases"
)

// handleToListCommits はリポジトリのコミット一覧を取得して、結果をJSON形式で返します
func (c *GitHubClient) handleToListCommits(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := request.RequireString("owner")
	if err != nil {
		return nil, err
	}
	repo, err := request.RequireString("repo")
	if err != nil {
		return nil, err
	}
	page := request.GetInt("page", 1)
	perPage := request.GetInt("per_page", 30)
	sha := request.GetString("sha", "")

	// usecasesレイヤーのサービスを使用
	service := usecases.NewGitHubRepositoryService(c.token)
	result, err := service.HandleToListCommits(owner, repo, page, perPage, sha)
	if err != nil {
		return nil, err
	}

	return returnJSONResult(result)
}

// handleToSearchRepositories はGitHubリポジトリを検索して、結果をJSON形式で返します
func (c *GitHubClient) handleToSearchRepositories(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	query, err := request.RequireString("query")
	if err != nil {
		return nil, err
	}
	page := request.GetInt("page", 1)
	perPage := request.GetInt("per_page", 30)

	// usecasesレイヤーのサービスを使用
	service := usecases.NewGitHubRepositoryService(c.token)
	result, err := service.HandleToSearchRepositories(query, page, perPage)
	if err != nil {
		return nil, err
	}

	return returnJSONResult(result)
}

// handleToGetUserRepositories はユーザーのリポジトリ一覧を取得して、結果をJSON形式で返します
func (c *GitHubClient) handleToGetUserRepositories(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	username, err := request.RequireString("username")
	if err != nil {
		return nil, err
	}

	// パラメータを取得
	sort := request.GetString("sort", "")
	direction := request.GetString("direction", "")
	type_ := request.GetString("type", "")
	perPage := request.GetInt("per_page", 0)
	page := request.GetInt("page", 0)

	// usecasesレイヤーのサービスを使用
	service := usecases.NewGitHubRepositoryService(c.token)
	result, err := service.HandleToGetUserRepositories(username, sort, direction, type_, perPage, page)
	if err != nil {
		return nil, err
	}

	return returnJSONResult(result)
}

// handleToGetFileContents はリポジトリからファイルの内容を取得して、結果をJSON形式で返します
func (c *GitHubClient) handleToGetFileContents(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := request.RequireString("owner")
	if err != nil {
		return nil, err
	}
	repo, err := request.RequireString("repo")
	if err != nil {
		return nil, err
	}
	path, err := request.RequireString("path")
	if err != nil {
		return nil, err
	}
	branch := request.GetString("branch", "")

	// usecasesレイヤーのサービスを使用
	service := usecases.NewGitHubRepositoryService(c.token)
	result, err := service.HandleToGetFileContents(owner, repo, path, branch)
	if err != nil {
		return nil, err
	}

	return returnJSONResult(result)
}

// setGitHubRepositoryServer は受け取ったMCPサーバにGitHubリポジトリ用のツールを付与して、そのMCPサーバを返します。
func setGitHubRepositoryServer(token string, s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	// GitHubクライアントを初期化
	client := NewGitHubClient(token)

	// ツール1: リポジトリ検索
	searchRepositoriesTool := mcpInfra.NewTool("search_repositories",
		mcpInfra.WithDescription("Search for GitHub repositories"),
		mcpInfra.WithString("query",
			mcpInfra.Required(),
			mcpInfra.Description("Search query"),
		),
		mcpInfra.WithNumber("page",
			mcpInfra.Description("Page number (default: 1)"),
		),
		mcpInfra.WithNumber("per_page",
			mcpInfra.Description("Results per page (default: 30, max: 100)"),
		),
	)
	mcpInfra.AddTool(s, searchRepositoriesTool, client.handleToSearchRepositories)

	// ツール2: ユーザーリポジトリの検索
	getUserRepositoriesTool := mcpInfra.NewTool("get_user_repositories",
		mcpInfra.WithDescription("Get repositories for a specific GitHub user"),
		mcpInfra.WithString("username",
			mcpInfra.Required(),
			mcpInfra.Description("GitHub username"),
		),
		mcpInfra.WithNumber("per_page",
			mcpInfra.Description("Results per page (default: 30, max: 100)"),
		),
		mcpInfra.WithNumber("page",
			mcpInfra.Description("Page number (default: 1)"),
		),
		mcpInfra.WithString("sort",
			mcpInfra.Description("Sort field: created, updated, pushed, full_name (default: full_name)"),
			mcpInfra.Enum("created", "updated", "pushed", "full_name"),
		),
		mcpInfra.WithString("direction",
			mcpInfra.Description("Sort direction: asc or desc (default: desc)"),
			mcpInfra.Enum("asc", "desc"),
		),
		mcpInfra.WithString("type",
			mcpInfra.Description("Type of repositories to include: all, owner, member, public, private (default: all)"),
			mcpInfra.Enum("all", "owner", "member", "public", "private"),
		),
	)
	mcpInfra.AddTool(s, getUserRepositoriesTool, client.handleToGetUserRepositories)

	// ツール3: ファイル内容の取得
	getFileContentsTool := mcpInfra.NewTool("get_file_contents",
		mcpInfra.WithDescription("Get the contents of a file from a GitHub repository"),
		mcpInfra.WithString("owner",
			mcpInfra.Required(),
			mcpInfra.Description("Repository owner"),
		),
		mcpInfra.WithString("repo",
			mcpInfra.Required(),
			mcpInfra.Description("Repository name"),
		),
		mcpInfra.WithString("path",
			mcpInfra.Required(),
			mcpInfra.Description("File path within the repository"),
		),
		mcpInfra.WithString("branch",
			mcpInfra.Description("Branch name (default: repository's default branch)"),
		),
	)
	mcpInfra.AddTool(s, getFileContentsTool, client.handleToGetFileContents)

	// ツール4: コミット一覧の取得
	listCommitsTool := mcpInfra.NewTool("list_commits",
		mcpInfra.WithDescription("Get list of commits of a branch in a GitHub repository"),
		mcpInfra.WithString("owner",
			mcpInfra.Required(),
			mcpInfra.Description("Repository owner"),
		),
		mcpInfra.WithString("repo",
			mcpInfra.Required(),
			mcpInfra.Description("Repository name"),
		),
		mcpInfra.WithNumber("page",
			mcpInfra.Description("Page number (default: 1)"),
		),
		mcpInfra.WithNumber("per_page",
			mcpInfra.Description("Results per page (default: 30, max: 100)"),
		),
		mcpInfra.WithString("sha",
			mcpInfra.Description("SHA or branch name to start listing commits from"),
		),
	)
	mcpInfra.AddTool(s, listCommitsTool, client.handleToListCommits)

	return s
}
