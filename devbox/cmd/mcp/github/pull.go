package github

import (
	"context"

	usecases "github.com/landmaster135/devbox/internal/github/usecases"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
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
func (h *PullRequestHandler) handleToCreatePullRequest(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := requiredString(request, "owner")
	if err != nil {
		return nil, err
	}
	repo, err := requiredString(request, "repo")
	if err != nil {
		return nil, err
	}
	title, err := requiredString(request, "title")
	if err != nil {
		return nil, err
	}
	head, err := requiredString(request, "head")
	if err != nil {
		return nil, err
	}
	base, err := requiredString(request, "base")
	if err != nil {
		return nil, err
	}

	body := getString(request, "body", "")
	draft := getBool(request, "draft", false)

	result, err := h.pullRequestService.HandleToCreatePullRequest(owner, repo, title, head, base, body, draft)
	if err != nil {
		return nil, err
	}

	return textResult(result), nil
}

// handleToCreatePullRequestReview はプルリクエストにレビューを作成して、結果をJSON形式で返します
func (h *PullRequestHandler) handleToCreatePullRequestReview(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := requiredString(request, "owner")
	if err != nil {
		return nil, err
	}
	repo, err := requiredString(request, "repo")
	if err != nil {
		return nil, err
	}
	pullNumber, err := requiredInt(request, "pull_number")
	if err != nil {
		return nil, err
	}

	event := getString(request, "event", "")
	body := getString(request, "body", "")

	result, err := h.pullRequestService.HandleToCreatePullRequestReview(owner, repo, pullNumber, event, body)
	if err != nil {
		return nil, err
	}

	return textResult(result), nil
}

// handleToMergePullRequest はプルリクエストをマージして、結果をJSON形式で返します
func (h *PullRequestHandler) handleToMergePullRequest(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := requiredString(request, "owner")
	if err != nil {
		return nil, err
	}
	repo, err := requiredString(request, "repo")
	if err != nil {
		return nil, err
	}
	pullNumber, err := requiredInt(request, "pull_number")
	if err != nil {
		return nil, err
	}

	commitTitle := getString(request, "commit_title", "")
	commitMessage := getString(request, "commit_message", "")
	mergeMethod := getString(request, "merge_method", "")

	result, err := h.pullRequestService.HandleToMergePullRequest(owner, repo, pullNumber, commitTitle, commitMessage, mergeMethod)
	if err != nil {
		return nil, err
	}

	return textResult(result), nil
}

// handleToGetPullRequestFiles はプルリクエストで変更されたファイル一覧を取得して、結果をJSON形式で返します
func (h *PullRequestHandler) handleToGetPullRequestFiles(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := requiredString(request, "owner")
	if err != nil {
		return nil, err
	}
	repo, err := requiredString(request, "repo")
	if err != nil {
		return nil, err
	}
	pullNumber, err := requiredInt(request, "pull_number")
	if err != nil {
		return nil, err
	}

	result, err := h.pullRequestService.HandleToGetPullRequestFiles(owner, repo, pullNumber)
	if err != nil {
		return nil, err
	}

	return textResult(result), nil
}

// handleToGetPullRequestStatus はプルリクエストのステータスを取得して、結果をJSON形式で返します
func (h *PullRequestHandler) handleToGetPullRequestStatus(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := requiredString(request, "owner")
	if err != nil {
		return nil, err
	}
	repo, err := requiredString(request, "repo")
	if err != nil {
		return nil, err
	}
	pullNumber, err := requiredInt(request, "pull_number")
	if err != nil {
		return nil, err
	}

	result, err := h.pullRequestService.HandleToGetPullRequestStatus(owner, repo, pullNumber)
	if err != nil {
		return nil, err
	}

	return textResult(result), nil
}

// handleToUpdatePullRequestBranch はプルリクエストのブランチを更新して、結果をJSON形式で返します
func (h *PullRequestHandler) handleToUpdatePullRequestBranch(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := requiredString(request, "owner")
	if err != nil {
		return nil, err
	}
	repo, err := requiredString(request, "repo")
	if err != nil {
		return nil, err
	}
	pullNumber, err := requiredInt(request, "pull_number")
	if err != nil {
		return nil, err
	}

	expectedHeadSHA := getString(request, "expected_head_sha", "")

	result, err := h.pullRequestService.HandleToUpdatePullRequestBranch(owner, repo, pullNumber, expectedHeadSHA)
	if err != nil {
		return nil, err
	}

	return textResult(result), nil
}

// handleToGetPullRequestComments はプルリクエストのコメントを取得して、結果をJSON形式で返します
func (h *PullRequestHandler) handleToGetPullRequestComments(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := requiredString(request, "owner")
	if err != nil {
		return nil, err
	}
	repo, err := requiredString(request, "repo")
	if err != nil {
		return nil, err
	}
	pullNumber, err := requiredInt(request, "pull_number")
	if err != nil {
		return nil, err
	}

	result, err := h.pullRequestService.HandleToGetPullRequestComments(owner, repo, pullNumber)
	if err != nil {
		return nil, err
	}

	return textResult(result), nil
}

// handleToGetPullRequestReviews はプルリクエストのレビューを取得して、結果をJSON形式で返します
func (h *PullRequestHandler) handleToGetPullRequestReviews(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := requiredString(request, "owner")
	if err != nil {
		return nil, err
	}
	repo, err := requiredString(request, "repo")
	if err != nil {
		return nil, err
	}
	pullNumber, err := requiredInt(request, "pull_number")
	if err != nil {
		return nil, err
	}

	result, err := h.pullRequestService.HandleToGetPullRequestReviews(owner, repo, pullNumber)
	if err != nil {
		return nil, err
	}

	return textResult(result), nil
}

// handleToListPullRequests はリポジトリのプルリクエスト一覧を取得して、結果をJSON形式で返します
func (h *PullRequestHandler) handleToListPullRequests(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := requiredString(request, "owner")
	if err != nil {
		return nil, err
	}
	repo, err := requiredString(request, "repo")
	if err != nil {
		return nil, err
	}

	state := getString(request, "state", "")
	sort := getString(request, "sort", "")
	direction := getString(request, "direction", "")
	head := getString(request, "head", "")
	base := getString(request, "base", "")
	perPage := getInt(request, "per_page", 30)
	page := getInt(request, "page", 1)

	result, err := h.pullRequestService.HandleToListPullRequests(owner, repo, state, sort, direction, head, base, perPage, page)
	if err != nil {
		return nil, err
	}

	return textResult(result), nil
}

// handleToCreatePullRequestWithCurrentBranch は指定されたリポジトリパスの現在のブランチを使用してプルリクエストを作成して、結果をJSON形式で返します
func (h *PullRequestHandler) handleToCreatePullRequestWithCurrentBranch(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := requiredString(request, "owner")
	if err != nil {
		return nil, err
	}
	repo, err := requiredString(request, "repo")
	if err != nil {
		return nil, err
	}
	title, err := requiredString(request, "title")
	if err != nil {
		return nil, err
	}
	base, err := requiredString(request, "base")
	if err != nil {
		return nil, err
	}
	repoPath, err := requiredString(request, "repo_path")
	if err != nil {
		return nil, err
	}

	body := getString(request, "body", "")
	draft := getBool(request, "draft", false)

	result, err := h.pullRequestService.HandleToCreatePullRequestWithCurrentBranch(owner, repo, title, base, body, draft, repoPath)
	if err != nil {
		return nil, err
	}

	return textResult(result), nil
}

// handleToUpdatePullRequest は既存のプルリクエストのタイトルと本文を更新して、結果をJSON形式で返します
func (h *PullRequestHandler) handleToUpdatePullRequest(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := requiredString(request, "owner")
	if err != nil {
		return nil, err
	}
	repo, err := requiredString(request, "repo")
	if err != nil {
		return nil, err
	}
	pullNumber, err := requiredInt(request, "pull_number")
	if err != nil {
		return nil, err
	}

	title := getString(request, "title", "")
	body := getString(request, "body", "")

	result, err := h.pullRequestService.HandleToUpdatePullRequest(owner, repo, pullNumber, title, body)
	if err != nil {
		return nil, err
	}

	return textResult(result), nil
}

// setGitHubPullRequestServer は受け取ったMCPサーバにGitHubプルリクエスト用のツールを付与して、そのMCPサーバを返します。
func setGitHubPullRequestServer(token string, s *mcpInfraUsecases.Server) (*mcpInfraUsecases.Server, error) {
	// PullRequestHandlerを初期化
	handler := NewPullRequestHandler(token)

	// ツール1: プルリクエストの作成
	createPullRequestTool := mcpInfra.NewTool(
		"create_pull_request",
		"Create a new pull request in a GitHub repository",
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
			Name:        "title",
			Type:        "string",
			Required:    true,
			Description: "Pull request title",
		},
		mcpInfraUsecases.Property{
			Name:        "head",
			Type:        "string",
			Required:    true,
			Description: "The name of the branch where your changes are implemented",
		},
		mcpInfraUsecases.Property{
			Name:        "base",
			Type:        "string",
			Required:    true,
			Description: "The name of the branch you want the changes pulled into",
		},
		mcpInfraUsecases.Property{
			Name:        "body",
			Type:        "string",
			Required:    false,
			Description: "Pull request body",
		},
		mcpInfraUsecases.Property{
			Name:        "draft",
			Type:        "boolean",
			Required:    false,
			Description: "Whether to create a draft pull request",
		},
	)
	if err := mcpInfra.AddTool(s, createPullRequestTool, handler.handleToCreatePullRequest); err != nil {
		return nil, err
	}

	// ツール2: プルリクエストレビューの作成
	createPullRequestReviewTool := mcpInfra.NewTool(
		"create_pull_request_review",
		"Create a review on a pull request",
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
			Name:        "pull_number",
			Type:        "integer",
			Required:    true,
			Description: "Pull request number",
		},
		mcpInfraUsecases.Property{
			Name:        "event",
			Type:        "string",
			Required:    false,
			Description: "Review event: APPROVE, REQUEST_CHANGES, COMMENT",
			Enum:        []string{"APPROVE", "REQUEST_CHANGES", "COMMENT"},
		},
		mcpInfraUsecases.Property{
			Name:        "body",
			Type:        "string",
			Required:    false,
			Description: "Review body",
		},
	)
	if err := mcpInfra.AddTool(s, createPullRequestReviewTool, handler.handleToCreatePullRequestReview); err != nil {
		return nil, err
	}

	// ツール3: プルリクエストのマージ
	mergePullRequestTool := mcpInfra.NewTool(
		"merge_pull_request",
		"Merge a pull request",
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
			Name:        "pull_number",
			Type:        "integer",
			Required:    true,
			Description: "Pull request number",
		},
		mcpInfraUsecases.Property{
			Name:        "commit_title",
			Type:        "string",
			Required:    false,
			Description: "Title for the automatic commit message",
		},
		mcpInfraUsecases.Property{
			Name:        "commit_message",
			Type:        "string",
			Required:    false,
			Description: "Extra detail to append to automatic commit message",
		},
		mcpInfraUsecases.Property{
			Name:        "merge_method",
			Type:        "string",
			Required:    false,
			Description: "Merge method to use: merge, squash, rebase",
			Enum:        []string{"merge", "squash", "rebase"},
		},
	)
	if err := mcpInfra.AddTool(s, mergePullRequestTool, handler.handleToMergePullRequest); err != nil {
		return nil, err
	}

	// ツール4: プルリクエストのファイル一覧取得
	getPullRequestFilesTool := mcpInfra.NewTool(
		"get_pull_request_files",
		"Get the list of files changed in a pull request",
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
			Name:        "pull_number",
			Type:        "integer",
			Required:    true,
			Description: "Pull request number",
		},
	)
	if err := mcpInfra.AddTool(s, getPullRequestFilesTool, handler.handleToGetPullRequestFiles); err != nil {
		return nil, err
	}

	// ツール5: プルリクエストのステータス取得
	getPullRequestStatusTool := mcpInfra.NewTool(
		"get_pull_request_status",
		"Get the combined status of all status checks for a pull request",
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
			Name:        "pull_number",
			Type:        "integer",
			Required:    true,
			Description: "Pull request number",
		},
	)
	if err := mcpInfra.AddTool(s, getPullRequestStatusTool, handler.handleToGetPullRequestStatus); err != nil {
		return nil, err
	}

	// ツール6: プルリクエストブランチの更新
	updatePullRequestBranchTool := mcpInfra.NewTool(
		"update_pull_request_branch",
		"Update a pull request branch with the latest changes from the base branch",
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
			Name:        "pull_number",
			Type:        "integer",
			Required:    true,
			Description: "Pull request number",
		},
		mcpInfraUsecases.Property{
			Name:        "expected_head_sha",
			Type:        "string",
			Required:    false,
			Description: "The expected SHA of the pull request head",
		},
	)
	if err := mcpInfra.AddTool(s, updatePullRequestBranchTool, handler.handleToUpdatePullRequestBranch); err != nil {
		return nil, err
	}

	// ツール7: プルリクエストコメントの取得
	getPullRequestCommentsTool := mcpInfra.NewTool(
		"get_pull_request_comments",
		"Get the review comments on a pull request",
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
			Name:        "pull_number",
			Type:        "integer",
			Required:    true,
			Description: "Pull request number",
		},
	)
	if err := mcpInfra.AddTool(s, getPullRequestCommentsTool, handler.handleToGetPullRequestComments); err != nil {
		return nil, err
	}

	// ツール8: プルリクエストレビューの取得
	getPullRequestReviewsTool := mcpInfra.NewTool(
		"get_pull_request_reviews",
		"Get the reviews on a pull request",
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
			Name:        "pull_number",
			Type:        "integer",
			Required:    true,
			Description: "Pull request number",
		},
	)
	if err := mcpInfra.AddTool(s, getPullRequestReviewsTool, handler.handleToGetPullRequestReviews); err != nil {
		return nil, err
	}

	// ツール9: プルリクエスト一覧の取得
	listPullRequestsTool := mcpInfra.NewTool(
		"list_pull_requests",
		"List and filter repository pull requests",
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
			Name:        "state",
			Type:        "string",
			Required:    false,
			Description: "Pull request state: open, closed, or all (default: open)",
			Enum:        []string{"open", "closed", "all"},
		},
		mcpInfraUsecases.Property{
			Name:        "sort",
			Type:        "string",
			Required:    false,
			Description: "Sort field: created, updated, popularity, long-running (default: created)",
			Enum:        []string{"created", "updated", "popularity", "long-running"},
		},
		mcpInfraUsecases.Property{
			Name:        "direction",
			Type:        "string",
			Required:    false,
			Description: "Sort direction: asc or desc (default: desc)",
			Enum:        []string{"asc", "desc"},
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
			Name:        "head",
			Type:        "string",
			Required:    false,
			Description: "Filter by head user or head organization and branch name in the format of 'user:ref-name' or 'organization:ref-name'",
		},
		mcpInfraUsecases.Property{
			Name:        "base",
			Type:        "string",
			Required:    false,
			Description: "Filter by base branch name",
		},
	)
	if err := mcpInfra.AddTool(s, listPullRequestsTool, handler.handleToListPullRequests); err != nil {
		return nil, err
	}

	// ツール10: 現在のブランチを使用したプルリクエストの作成
	createPullRequestWithCurrentBranchTool := mcpInfra.NewTool(
		"create_pull_request_with_current_branch",
		"Create a new pull request using the current Git branch from specified repository path",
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
			Name:        "title",
			Type:        "string",
			Required:    true,
			Description: "Pull request title",
		},
		mcpInfraUsecases.Property{
			Name:        "base",
			Type:        "string",
			Required:    true,
			Description: "The name of the branch you want the changes pulled into",
		},
		mcpInfraUsecases.Property{
			Name:        "repo_path",
			Type:        "string",
			Required:    true,
			Description: "Absolute path to the local Git repository",
		},
		mcpInfraUsecases.Property{
			Name:        "body",
			Type:        "string",
			Required:    false,
			Description: "Pull request body",
		},
		mcpInfraUsecases.Property{
			Name:        "draft",
			Type:        "boolean",
			Required:    false,
			Description: "Whether to create a draft pull request",
		},
	)
	if err := mcpInfra.AddTool(s, createPullRequestWithCurrentBranchTool, handler.handleToCreatePullRequestWithCurrentBranch); err != nil {
		return nil, err
	}

	// ツール11: プルリクエストの更新
	updatePullRequestTool := mcpInfra.NewTool(
		"update_pull_request",
		"Update an existing pull request in a GitHub repository",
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
			Name:        "pull_number",
			Type:        "integer",
			Required:    true,
			Description: "Pull request number",
		},
		mcpInfraUsecases.Property{
			Name:        "title",
			Type:        "string",
			Required:    false,
			Description: "New pull request title",
		},
		mcpInfraUsecases.Property{
			Name:        "body",
			Type:        "string",
			Required:    false,
			Description: "New pull request body",
		},
	)
	if err := mcpInfra.AddTool(s, updatePullRequestTool, handler.handleToUpdatePullRequest); err != nil {
		return nil, err
	}

	return s, nil
}
