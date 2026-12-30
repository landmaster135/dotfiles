package github

import (
	"context"

	usecases "github.com/landmaster135/devbox/internal/github/usecases"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
)

// handleToListCommits はリポジトリのコミット一覧を取得して、結果をJSON形式で返します
func (c *GitHubClient) handleToListCommits(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := requiredString(request, "owner")
	if err != nil {
		return nil, err
	}
	repo, err := requiredString(request, "repo")
	if err != nil {
		return nil, err
	}
	page := getInt(request, "page", 1)
	perPage := getInt(request, "per_page", 30)
	sha := getString(request, "sha", "")

	// usecasesレイヤーのサービスを使用
	service := usecases.NewGitHubRepositoryService(c.token)
	result, err := service.HandleToListCommits(owner, repo, page, perPage, sha)
	if err != nil {
		return nil, err
	}

	return returnJSONResult(result)
}

// handleToSearchRepositories はGitHubリポジトリを検索して、結果をJSON形式で返します
func (c *GitHubClient) handleToSearchRepositories(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	query, err := requiredString(request, "query")
	if err != nil {
		return nil, err
	}
	page := getInt(request, "page", 1)
	perPage := getInt(request, "per_page", 30)

	// usecasesレイヤーのサービスを使用
	service := usecases.NewGitHubRepositoryService(c.token)
	result, err := service.HandleToSearchRepositories(query, page, perPage)
	if err != nil {
		return nil, err
	}

	return returnJSONResult(result)
}

// handleToGetUserRepositories はユーザーのリポジトリ一覧を取得して、結果をJSON形式で返します
func (c *GitHubClient) handleToGetUserRepositories(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	username, err := requiredString(request, "username")
	if err != nil {
		return nil, err
	}

	// パラメータを取得
	sort := getString(request, "sort", "")
	direction := getString(request, "direction", "")
	type_ := getString(request, "type", "")
	perPage := getInt(request, "per_page", 0)
	page := getInt(request, "page", 0)

	// usecasesレイヤーのサービスを使用
	service := usecases.NewGitHubRepositoryService(c.token)
	result, err := service.HandleToGetUserRepositories(username, sort, direction, type_, perPage, page)
	if err != nil {
		return nil, err
	}

	return returnJSONResult(result)
}

// handleToGetFileContents はリポジトリからファイルの内容を取得して、結果をJSON形式で返します
func (c *GitHubClient) handleToGetFileContents(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := requiredString(request, "owner")
	if err != nil {
		return nil, err
	}
	repo, err := requiredString(request, "repo")
	if err != nil {
		return nil, err
	}
	path, err := requiredString(request, "path")
	if err != nil {
		return nil, err
	}
	branch := getString(request, "branch", "")

	// usecasesレイヤーのサービスを使用
	service := usecases.NewGitHubRepositoryService(c.token)
	result, err := service.HandleToGetFileContents(owner, repo, path, branch)
	if err != nil {
		return nil, err
	}

	return returnJSONResult(result)
}

// setGitHubRepositoryServer は受け取ったMCPサーバにGitHubリポジトリ用のツールを付与して、そのMCPサーバを返します。
func setGitHubRepositoryServer(token string, s *mcpInfraUsecases.Server) (*mcpInfraUsecases.Server, error) {
	// GitHubクライアントを初期化
	client := NewGitHubClient(token)

	// ツール1: リポジトリ検索
	searchRepositoriesTool := mcpInfra.NewTool(
		"search_repositories",
		"Search for GitHub repositories",
		mcpInfraUsecases.Property{
			Name:        "query",
			Type:        "string",
			Required:    true,
			Description: "Search query",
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
	if err := mcpInfra.AddTool(s, searchRepositoriesTool, client.handleToSearchRepositories); err != nil {
		return nil, err
	}

	// ツール2: ユーザーリポジトリの検索
	getUserRepositoriesTool := mcpInfra.NewTool(
		"get_user_repositories",
		"Get repositories for a specific GitHub user",
		mcpInfraUsecases.Property{
			Name:        "username",
			Type:        "string",
			Required:    true,
			Description: "GitHub username",
		},
		mcpInfraUsecases.Property{
			Name:        "per_page",
			Type:        "integer",
			Required:    false,
			Description: "Results per page (default: 30, max: 100)",
		},
		mcpInfraUsecases.Property{
			Name:        "page",
			Type:        "integer",
			Required:    false,
			Description: "Page number (default: 1)",
		},
		mcpInfraUsecases.Property{
			Name:        "sort",
			Type:        "string",
			Required:    false,
			Description: "Sort field: created, updated, pushed, full_name (default: full_name)",
			Enum:        []string{"created", "updated", "pushed", "full_name"},
		},
		mcpInfraUsecases.Property{
			Name:        "direction",
			Type:        "string",
			Required:    false,
			Description: "Sort direction: asc or desc (default: desc)",
			Enum:        []string{"asc", "desc"},
		},
		mcpInfraUsecases.Property{
			Name:        "type",
			Type:        "string",
			Required:    false,
			Description: "Type of repositories to include: all, owner, member, public, private (default: all)",
			Enum:        []string{"all", "owner", "member", "public", "private"},
		},
	)
	if err := mcpInfra.AddTool(s, getUserRepositoriesTool, client.handleToGetUserRepositories); err != nil {
		return nil, err
	}

	// ツール3: ファイル内容の取得
	getFileContentsTool := mcpInfra.NewTool(
		"get_file_contents",
		"Get the contents of a file from a GitHub repository",
		mcpInfraUsecases.Property{
			Name:        "owner",
			Type:        "string",
			Required:    true,
			Description: "Repository owner",
		},
		mcpInfraUsecases.Property{
			Name:        "repo",
			Type:        "string",
			Required:    true,
			Description: "Repository name",
		},
		mcpInfraUsecases.Property{
			Name:        "path",
			Type:        "string",
			Required:    true,
			Description: "File path within the repository",
		},
		mcpInfraUsecases.Property{
			Name:        "branch",
			Type:        "string",
			Required:    false,
			Description: "Branch name (default: repository's default branch)",
		},
	)
	if err := mcpInfra.AddTool(s, getFileContentsTool, client.handleToGetFileContents); err != nil {
		return nil, err
	}

	// ツール4: コミット一覧の取得
	listCommitsTool := mcpInfra.NewTool(
		"list_commits",
		"Get list of commits of a branch in a GitHub repository",
		mcpInfraUsecases.Property{
			Name:        "owner",
			Type:        "string",
			Required:    true,
			Description: "Repository owner",
		},
		mcpInfraUsecases.Property{
			Name:        "repo",
			Type:        "string",
			Required:    true,
			Description: "Repository name",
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
		mcpInfraUsecases.Property{
			Name:        "sha",
			Type:        "string",
			Required:    false,
			Description: "SHA or branch name to start listing commits from",
		},
	)
	if err := mcpInfra.AddTool(s, listCommitsTool, client.handleToListCommits); err != nil {
		return nil, err
	}

	return s, nil
}
