package github

import (
	"context"

	usecases "github.com/landmaster135/devbox/internal/github/usecases"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/usecases"
)

// PullRequestHandler はPull Request関連のMCPハンドラーを管理します
type PullRequestHandler struct {
	pullRequestService *usecases.GitHubPullRequestService
}

// NewPullRequestHandler は新しいPullRequestHandlerを作成します
func NewPullRequestHandler(token string) *PullRequestHandler {
	return &PullRequestHandler{
		pullRequestService: usecases.NewGitHubPullRequestService(token),
	}
}

// handleToCreatePullRequest は新しいプルリクエストを作成して、結果をJSON形式で返します
func (h *PullRequestHandler) handleToCreatePullRequest(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := request.RequireString("owner")
	if err != nil {
		return nil, err
	}
	repo, err := request.RequireString("repo")
	if err != nil {
		return nil, err
	}
	title, err := request.RequireString("title")
	if err != nil {
		return nil, err
	}
	head, err := request.RequireString("head")
	if err != nil {
		return nil, err
	}
	base, err := request.RequireString("base")
	if err != nil {
		return nil, err
	}

	body := request.GetString("body", "")
	draft := request.GetBool("draft", false)

	result, err := h.pullRequestService.HandleToCreatePullRequest(owner, repo, title, head, base, body, draft)
	if err != nil {
		return nil, err
	}

	return mcpInfra.NewToolResultText(result), nil
}

// handleToCreatePullRequestReview はプルリクエストにレビューを作成して、結果をJSON形式で返します
func (h *PullRequestHandler) handleToCreatePullRequestReview(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := request.RequireString("owner")
	if err != nil {
		return nil, err
	}
	repo, err := request.RequireString("repo")
	if err != nil {
		return nil, err
	}
	pullNumber, err := request.RequireInt("pull_number")
	if err != nil {
		return nil, err
	}

	event := request.GetString("event", "")
	body := request.GetString("body", "")

	result, err := h.pullRequestService.HandleToCreatePullRequestReview(owner, repo, pullNumber, event, body)
	if err != nil {
		return nil, err
	}

	return mcpInfra.NewToolResultText(result), nil
}

// handleToMergePullRequest はプルリクエストをマージして、結果をJSON形式で返します
func (h *PullRequestHandler) handleToMergePullRequest(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := request.RequireString("owner")
	if err != nil {
		return nil, err
	}
	repo, err := request.RequireString("repo")
	if err != nil {
		return nil, err
	}
	pullNumber, err := request.RequireInt("pull_number")
	if err != nil {
		return nil, err
	}

	commitTitle := request.GetString("commit_title", "")
	commitMessage := request.GetString("commit_message", "")
	mergeMethod := request.GetString("merge_method", "")

	result, err := h.pullRequestService.HandleToMergePullRequest(owner, repo, pullNumber, commitTitle, commitMessage, mergeMethod)
	if err != nil {
		return nil, err
	}

	return mcpInfra.NewToolResultText(result), nil
}

// handleToGetPullRequestFiles はプルリクエストで変更されたファイル一覧を取得して、結果をJSON形式で返します
func (h *PullRequestHandler) handleToGetPullRequestFiles(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := request.RequireString("owner")
	if err != nil {
		return nil, err
	}
	repo, err := request.RequireString("repo")
	if err != nil {
		return nil, err
	}
	pullNumber, err := request.RequireInt("pull_number")
	if err != nil {
		return nil, err
	}

	result, err := h.pullRequestService.HandleToGetPullRequestFiles(owner, repo, pullNumber)
	if err != nil {
		return nil, err
	}

	return mcpInfra.NewToolResultText(result), nil
}

// handleToGetPullRequestStatus はプルリクエストのステータスを取得して、結果をJSON形式で返します
func (h *PullRequestHandler) handleToGetPullRequestStatus(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := request.RequireString("owner")
	if err != nil {
		return nil, err
	}
	repo, err := request.RequireString("repo")
	if err != nil {
		return nil, err
	}
	pullNumber, err := request.RequireInt("pull_number")
	if err != nil {
		return nil, err
	}

	result, err := h.pullRequestService.HandleToGetPullRequestStatus(owner, repo, pullNumber)
	if err != nil {
		return nil, err
	}

	return mcpInfra.NewToolResultText(result), nil
}

// handleToUpdatePullRequestBranch はプルリクエストのブランチを更新して、結果をJSON形式で返します
func (h *PullRequestHandler) handleToUpdatePullRequestBranch(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := request.RequireString("owner")
	if err != nil {
		return nil, err
	}
	repo, err := request.RequireString("repo")
	if err != nil {
		return nil, err
	}
	pullNumber, err := request.RequireInt("pull_number")
	if err != nil {
		return nil, err
	}

	expectedHeadSHA := request.GetString("expected_head_sha", "")

	result, err := h.pullRequestService.HandleToUpdatePullRequestBranch(owner, repo, pullNumber, expectedHeadSHA)
	if err != nil {
		return nil, err
	}

	return mcpInfra.NewToolResultText(result), nil
}

// handleToGetPullRequestComments はプルリクエストのコメントを取得して、結果をJSON形式で返します
func (h *PullRequestHandler) handleToGetPullRequestComments(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := request.RequireString("owner")
	if err != nil {
		return nil, err
	}
	repo, err := request.RequireString("repo")
	if err != nil {
		return nil, err
	}
	pullNumber, err := request.RequireInt("pull_number")
	if err != nil {
		return nil, err
	}

	result, err := h.pullRequestService.HandleToGetPullRequestComments(owner, repo, pullNumber)
	if err != nil {
		return nil, err
	}

	return mcpInfra.NewToolResultText(result), nil
}

// handleToGetPullRequestReviews はプルリクエストのレビューを取得して、結果をJSON形式で返します
func (h *PullRequestHandler) handleToGetPullRequestReviews(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := request.RequireString("owner")
	if err != nil {
		return nil, err
	}
	repo, err := request.RequireString("repo")
	if err != nil {
		return nil, err
	}
	pullNumber, err := request.RequireInt("pull_number")
	if err != nil {
		return nil, err
	}

	result, err := h.pullRequestService.HandleToGetPullRequestReviews(owner, repo, pullNumber)
	if err != nil {
		return nil, err
	}

	return mcpInfra.NewToolResultText(result), nil
}

// handleToListPullRequests はリポジトリのプルリクエスト一覧を取得して、結果をJSON形式で返します
func (h *PullRequestHandler) handleToListPullRequests(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := request.RequireString("owner")
	if err != nil {
		return nil, err
	}
	repo, err := request.RequireString("repo")
	if err != nil {
		return nil, err
	}

	state := request.GetString("state", "")
	sort := request.GetString("sort", "")
	direction := request.GetString("direction", "")
	head := request.GetString("head", "")
	base := request.GetString("base", "")
	perPage := request.GetInt("per_page", 30)
	page := request.GetInt("page", 1)

	result, err := h.pullRequestService.HandleToListPullRequests(owner, repo, state, sort, direction, head, base, perPage, page)
	if err != nil {
		return nil, err
	}

	return mcpInfra.NewToolResultText(result), nil
}

// handleToCreatePullRequestWithCurrentBranch は指定されたリポジトリパスの現在のブランチを使用してプルリクエストを作成して、結果をJSON形式で返します
func (h *PullRequestHandler) handleToCreatePullRequestWithCurrentBranch(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := request.RequireString("owner")
	if err != nil {
		return nil, err
	}
	repo, err := request.RequireString("repo")
	if err != nil {
		return nil, err
	}
	title, err := request.RequireString("title")
	if err != nil {
		return nil, err
	}
	base, err := request.RequireString("base")
	if err != nil {
		return nil, err
	}
	repoPath, err := request.RequireString("repo_path")
	if err != nil {
		return nil, err
	}

	body := request.GetString("body", "")
	draft := request.GetBool("draft", false)

	result, err := h.pullRequestService.HandleToCreatePullRequestWithCurrentBranch(owner, repo, title, base, body, draft, repoPath)
	if err != nil {
		return nil, err
	}

	return mcpInfra.NewToolResultText(result), nil
}

// handleToUpdatePullRequest は既存のプルリクエストのタイトルと本文を更新して、結果をJSON形式で返します
func (h *PullRequestHandler) handleToUpdatePullRequest(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := request.RequireString("owner")
	if err != nil {
		return nil, err
	}
	repo, err := request.RequireString("repo")
	if err != nil {
		return nil, err
	}
	pullNumber, err := request.RequireInt("pull_number")
	if err != nil {
		return nil, err
	}

	title := request.GetString("title", "")
	body := request.GetString("body", "")

	result, err := h.pullRequestService.HandleToUpdatePullRequest(owner, repo, pullNumber, title, body)
	if err != nil {
		return nil, err
	}

	return mcpInfra.NewToolResultText(result), nil
}

// setGitHubPullRequestServer は受け取ったMCPサーバにGitHubプルリクエスト用のツールを付与して、そのMCPサーバを返します。
func setGitHubPullRequestServer(token string, s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	// PullRequestHandlerを初期化
	handler := NewPullRequestHandler(token)

	// ツール1: プルリクエストの作成
	createPullRequestTool := mcpInfra.NewTool("create_pull_request",
		mcpInfra.WithDescription("Create a new pull request in a GitHub repository"),
		mcpInfra.WithString("owner",
			mcpInfra.Required(),
			mcpInfra.Description("Repository owner"),
		),
		mcpInfra.WithString("repo",
			mcpInfra.Required(),
			mcpInfra.Description("Repository name"),
		),
		mcpInfra.WithString("title",
			mcpInfra.Required(),
			mcpInfra.Description("Pull request title"),
		),
		mcpInfra.WithString("head",
			mcpInfra.Required(),
			mcpInfra.Description("The name of the branch where your changes are implemented"),
		),
		mcpInfra.WithString("base",
			mcpInfra.Required(),
			mcpInfra.Description("The name of the branch you want the changes pulled into"),
		),
		mcpInfra.WithString("body",
			mcpInfra.Description("Pull request body"),
		),
		mcpInfra.WithBoolean("draft",
			mcpInfra.Description("Whether to create a draft pull request"),
		),
	)
	mcpInfra.AddTool(s, createPullRequestTool, handler.handleToCreatePullRequest)

	// ツール2: プルリクエストレビューの作成
	createPullRequestReviewTool := mcpInfra.NewTool("create_pull_request_review",
		mcpInfra.WithDescription("Create a review on a pull request"),
		mcpInfra.WithString("owner",
			mcpInfra.Required(),
			mcpInfra.Description("Repository owner"),
		),
		mcpInfra.WithString("repo",
			mcpInfra.Required(),
			mcpInfra.Description("Repository name"),
		),
		mcpInfra.WithNumber("pull_number",
			mcpInfra.Required(),
			mcpInfra.Description("Pull request number"),
		),
		mcpInfra.WithString("event",
			mcpInfra.Description("Review event: APPROVE, REQUEST_CHANGES, COMMENT"),
			mcpInfra.Enum("APPROVE", "REQUEST_CHANGES", "COMMENT"),
		),
		mcpInfra.WithString("body",
			mcpInfra.Description("Review body"),
		),
	)
	mcpInfra.AddTool(s, createPullRequestReviewTool, handler.handleToCreatePullRequestReview)

	// ツール3: プルリクエストのマージ
	mergePullRequestTool := mcpInfra.NewTool("merge_pull_request",
		mcpInfra.WithDescription("Merge a pull request"),
		mcpInfra.WithString("owner",
			mcpInfra.Required(),
			mcpInfra.Description("Repository owner"),
		),
		mcpInfra.WithString("repo",
			mcpInfra.Required(),
			mcpInfra.Description("Repository name"),
		),
		mcpInfra.WithNumber("pull_number",
			mcpInfra.Required(),
			mcpInfra.Description("Pull request number"),
		),
		mcpInfra.WithString("commit_title",
			mcpInfra.Description("Title for the automatic commit message"),
		),
		mcpInfra.WithString("commit_message",
			mcpInfra.Description("Extra detail to append to automatic commit message"),
		),
		mcpInfra.WithString("merge_method",
			mcpInfra.Description("Merge method to use: merge, squash, rebase"),
			mcpInfra.Enum("merge", "squash", "rebase"),
		),
	)
	mcpInfra.AddTool(s, mergePullRequestTool, handler.handleToMergePullRequest)

	// ツール4: プルリクエストのファイル一覧取得
	getPullRequestFilesTool := mcpInfra.NewTool("get_pull_request_files",
		mcpInfra.WithDescription("Get the list of files changed in a pull request"),
		mcpInfra.WithString("owner",
			mcpInfra.Required(),
			mcpInfra.Description("Repository owner"),
		),
		mcpInfra.WithString("repo",
			mcpInfra.Required(),
			mcpInfra.Description("Repository name"),
		),
		mcpInfra.WithNumber("pull_number",
			mcpInfra.Required(),
			mcpInfra.Description("Pull request number"),
		),
	)
	mcpInfra.AddTool(s, getPullRequestFilesTool, handler.handleToGetPullRequestFiles)

	// ツール5: プルリクエストのステータス取得
	getPullRequestStatusTool := mcpInfra.NewTool("get_pull_request_status",
		mcpInfra.WithDescription("Get the combined status of all status checks for a pull request"),
		mcpInfra.WithString("owner",
			mcpInfra.Required(),
			mcpInfra.Description("Repository owner"),
		),
		mcpInfra.WithString("repo",
			mcpInfra.Required(),
			mcpInfra.Description("Repository name"),
		),
		mcpInfra.WithNumber("pull_number",
			mcpInfra.Required(),
			mcpInfra.Description("Pull request number"),
		),
	)
	mcpInfra.AddTool(s, getPullRequestStatusTool, handler.handleToGetPullRequestStatus)

	// ツール6: プルリクエストブランチの更新
	updatePullRequestBranchTool := mcpInfra.NewTool("update_pull_request_branch",
		mcpInfra.WithDescription("Update a pull request branch with the latest changes from the base branch"),
		mcpInfra.WithString("owner",
			mcpInfra.Required(),
			mcpInfra.Description("Repository owner"),
		),
		mcpInfra.WithString("repo",
			mcpInfra.Required(),
			mcpInfra.Description("Repository name"),
		),
		mcpInfra.WithNumber("pull_number",
			mcpInfra.Required(),
			mcpInfra.Description("Pull request number"),
		),
		mcpInfra.WithString("expected_head_sha",
			mcpInfra.Description("The expected SHA of the pull request head"),
		),
	)
	mcpInfra.AddTool(s, updatePullRequestBranchTool, handler.handleToUpdatePullRequestBranch)

	// ツール7: プルリクエストコメントの取得
	getPullRequestCommentsTool := mcpInfra.NewTool("get_pull_request_comments",
		mcpInfra.WithDescription("Get the review comments on a pull request"),
		mcpInfra.WithString("owner",
			mcpInfra.Required(),
			mcpInfra.Description("Repository owner"),
		),
		mcpInfra.WithString("repo",
			mcpInfra.Required(),
			mcpInfra.Description("Repository name"),
		),
		mcpInfra.WithNumber("pull_number",
			mcpInfra.Required(),
			mcpInfra.Description("Pull request number"),
		),
	)
	mcpInfra.AddTool(s, getPullRequestCommentsTool, handler.handleToGetPullRequestComments)

	// ツール8: プルリクエストレビューの取得
	getPullRequestReviewsTool := mcpInfra.NewTool("get_pull_request_reviews",
		mcpInfra.WithDescription("Get the reviews on a pull request"),
		mcpInfra.WithString("owner",
			mcpInfra.Required(),
			mcpInfra.Description("Repository owner"),
		),
		mcpInfra.WithString("repo",
			mcpInfra.Required(),
			mcpInfra.Description("Repository name"),
		),
		mcpInfra.WithNumber("pull_number",
			mcpInfra.Required(),
			mcpInfra.Description("Pull request number"),
		),
	)
	mcpInfra.AddTool(s, getPullRequestReviewsTool, handler.handleToGetPullRequestReviews)

	// ツール9: プルリクエスト一覧の取得
	listPullRequestsTool := mcpInfra.NewTool("list_pull_requests",
		mcpInfra.WithDescription("List and filter repository pull requests"),
		mcpInfra.WithString("owner",
			mcpInfra.Required(),
			mcpInfra.Description("Repository owner"),
		),
		mcpInfra.WithString("repo",
			mcpInfra.Required(),
			mcpInfra.Description("Repository name"),
		),
		mcpInfra.WithString("state",
			mcpInfra.Description("Pull request state: open, closed, or all (default: open)"),
			mcpInfra.Enum("open", "closed", "all"),
		),
		mcpInfra.WithString("sort",
			mcpInfra.Description("Sort field: created, updated, popularity, long-running (default: created)"),
			mcpInfra.Enum("created", "updated", "popularity", "long-running"),
		),
		mcpInfra.WithString("direction",
			mcpInfra.Description("Sort direction: asc or desc (default: desc)"),
			mcpInfra.Enum("asc", "desc"),
		),
		mcpInfra.WithNumber("per_page",
			mcpInfra.Description("Results per page (default: 30, max: 100)"),
		),
		mcpInfra.WithNumber("page",
			mcpInfra.Description("Page number (default: 1)"),
		),
		mcpInfra.WithString("head",
			mcpInfra.Description("Filter by head user or head organization and branch name in the format of 'user:ref-name' or 'organization:ref-name'"),
		),
		mcpInfra.WithString("base",
			mcpInfra.Description("Filter by base branch name"),
		),
	)
	mcpInfra.AddTool(s, listPullRequestsTool, handler.handleToListPullRequests)

	// ツール10: 現在のブランチを使用したプルリクエストの作成
	createPullRequestWithCurrentBranchTool := mcpInfra.NewTool("create_pull_request_with_current_branch",
		mcpInfra.WithDescription("Create a new pull request using the current Git branch from specified repository path"),
		mcpInfra.WithString("owner",
			mcpInfra.Required(),
			mcpInfra.Description("Repository owner"),
		),
		mcpInfra.WithString("repo",
			mcpInfra.Required(),
			mcpInfra.Description("Repository name"),
		),
		mcpInfra.WithString("title",
			mcpInfra.Required(),
			mcpInfra.Description("Pull request title"),
		),
		mcpInfra.WithString("base",
			mcpInfra.Required(),
			mcpInfra.Description("The name of the branch you want the changes pulled into"),
		),
		mcpInfra.WithString("repo_path",
			mcpInfra.Required(),
			mcpInfra.Description("Absolute path to the local Git repository"),
		),
		mcpInfra.WithString("body",
			mcpInfra.Description("Pull request body"),
		),
		mcpInfra.WithBoolean("draft",
			mcpInfra.Description("Whether to create a draft pull request"),
		),
	)
	mcpInfra.AddTool(s, createPullRequestWithCurrentBranchTool, handler.handleToCreatePullRequestWithCurrentBranch)

	// ツール11: プルリクエストの更新
	updatePullRequestTool := mcpInfra.NewTool("update_pull_request",
		mcpInfra.WithDescription("Update an existing pull request in a GitHub repository"),
		mcpInfra.WithString("owner",
			mcpInfra.Required(),
			mcpInfra.Description("Repository owner"),
		),
		mcpInfra.WithString("repo",
			mcpInfra.Required(),
			mcpInfra.Description("Repository name"),
		),
		mcpInfra.WithNumber("pull_number",
			mcpInfra.Required(),
			mcpInfra.Description("Pull request number"),
		),
		mcpInfra.WithString("title",
			mcpInfra.Description("New pull request title"),
		),
		mcpInfra.WithString("body",
			mcpInfra.Description("New pull request body"),
		),
	)
	mcpInfra.AddTool(s, updatePullRequestTool, handler.handleToUpdatePullRequest)

	return s
}
