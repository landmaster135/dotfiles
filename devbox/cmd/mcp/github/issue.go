package github

import (
	"context"

	"github.com/landmaster135/devbox/internal/github/usecases"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/usecases"
)

// IssueHandler はIssue関連のMCPハンドラーを管理します
type IssueHandler struct {
	issueService *usecases.GitHubIssueService
}

// NewIssueHandler は新しいIssueHandlerを作成します
func NewIssueHandler(token string) *IssueHandler {
	return &IssueHandler{
		issueService: usecases.NewGitHubIssueService(token),
	}
}

// handleToCreateIssue は新しいイシューを作成して、結果をJSON形式で返します
func (h *IssueHandler) handleToCreateIssue(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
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

	body := request.GetString("body", "")

	// 配列パラメータを取得
	args := request.GetArguments()
	var labels []interface{}
	var assignees []interface{}

	if labelsVal, ok := args["labels"]; ok {
		if labelsArray, ok := labelsVal.([]interface{}); ok {
			labels = labelsArray
		}
	}

	if assigneesVal, ok := args["assignees"]; ok {
		if assigneesArray, ok := assigneesVal.([]interface{}); ok {
			assignees = assigneesArray
		}
	}

	result, err := h.issueService.HandleToCreateIssue(owner, repo, title, body, labels, assignees)
	if err != nil {
		return nil, err
	}

	return mcpInfra.NewToolResultText(result), nil
}

// handleToListIssues はリポジトリのイシュー一覧を取得して、結果をJSON形式で返します
func (h *IssueHandler) handleToListIssues(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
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
	perPage := request.GetInt("per_page", 30)
	page := request.GetInt("page", 1)
	issueNumber := request.GetInt("issue_number", 0)

	result, err := h.issueService.HandleToListIssues(owner, repo, state, sort, direction, perPage, page, issueNumber)
	if err != nil {
		return nil, err
	}

	return mcpInfra.NewToolResultText(result), nil
}

// handleToUpdateIssue は既存のイシューを更新して、結果をJSON形式で返します
func (h *IssueHandler) handleToUpdateIssue(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := request.RequireString("owner")
	if err != nil {
		return nil, err
	}

	repo, err := request.RequireString("repo")
	if err != nil {
		return nil, err
	}

	issueNumber := request.GetInt("issue_number", 0)
	title := request.GetString("title", "")
	body := request.GetString("body", "")
	state := request.GetString("state", "")

	// 配列パラメータを取得
	args := request.GetArguments()
	var labels []interface{}
	var assignees []interface{}

	if labelsVal, ok := args["labels"]; ok {
		if labelsArray, ok := labelsVal.([]interface{}); ok {
			labels = labelsArray
		}
	}

	if assigneesVal, ok := args["assignees"]; ok {
		if assigneesArray, ok := assigneesVal.([]interface{}); ok {
			assignees = assigneesArray
		}
	}

	result, err := h.issueService.HandleToUpdateIssue(owner, repo, issueNumber, title, body, state, labels, assignees)
	if err != nil {
		return nil, err
	}

	return mcpInfra.NewToolResultText(result), nil
}

// handleToAddIssueComment はイシューにコメントを追加して、結果をJSON形式で返します
func (h *IssueHandler) handleToAddIssueComment(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := request.RequireString("owner")
	if err != nil {
		return nil, err
	}

	repo, err := request.RequireString("repo")
	if err != nil {
		return nil, err
	}

	issueNumber := request.GetInt("issue_number", 0)

	body, err := request.RequireString("body")
	if err != nil {
		return nil, err
	}

	result, err := h.issueService.HandleToAddIssueComment(owner, repo, issueNumber, body)
	if err != nil {
		return nil, err
	}

	return mcpInfra.NewToolResultText(result), nil
}

// setGitHubIssueServer は受け取ったMCPサーバにGitHub用のツールを付与して、そのMCPサーバを返します。
func setGitHubIssueServer(token string, s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	// IssueHandlerを初期化
	handler := NewIssueHandler(token)

	// ツール1: イシューの作成
	createIssueTool := mcpInfra.NewTool("create_issue",
		mcpInfra.WithDescription("Create a new issue in a GitHub repository"),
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
			mcpInfra.Description("Issue title"),
		),
		mcpInfra.WithString("body",
			mcpInfra.Description("Issue body"),
		),
		mcpInfra.WithArray("labels",
			mcpInfra.Description("Issue labels"),
		),
		mcpInfra.WithArray("assignees",
			mcpInfra.Description("Users to assign to this issue"),
		),
	)
	mcpInfra.AddTool(s, createIssueTool, handler.handleToCreateIssue)

	// ツール2: イシュー一覧の取得
	listIssuesTool := mcpInfra.NewTool("list_issues",
		mcpInfra.WithDescription("List issues in a GitHub repository or get a specific issue by number"),
		mcpInfra.WithString("owner",
			mcpInfra.Required(),
			mcpInfra.Description("Repository owner"),
		),
		mcpInfra.WithString("repo",
			mcpInfra.Required(),
			mcpInfra.Description("Repository name"),
		),
		mcpInfra.WithString("state",
			mcpInfra.Description("Issue state: open, closed, or all (default: open)"),
			mcpInfra.Enum("open", "closed", "all"),
		),
		mcpInfra.WithString("sort",
			mcpInfra.Description("Sort field: created, updated, or comments (default: created)"),
			mcpInfra.Enum("created", "updated", "comments"),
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
		mcpInfra.WithNumber("issue_number",
			mcpInfra.Description("Issue number for getting a specific issue (optional)"),
		),
	)
	mcpInfra.AddTool(s, listIssuesTool, handler.handleToListIssues)

	// ツール3: イシューの更新
	updateIssueTool := mcpInfra.NewTool("update_issue",
		mcpInfra.WithDescription("Update an existing issue in a GitHub repository"),
		mcpInfra.WithString("owner",
			mcpInfra.Required(),
			mcpInfra.Description("Repository owner"),
		),
		mcpInfra.WithString("repo",
			mcpInfra.Required(),
			mcpInfra.Description("Repository name"),
		),
		mcpInfra.WithNumber("issue_number",
			mcpInfra.Required(),
			mcpInfra.Description("Issue number"),
		),
		mcpInfra.WithString("title",
			mcpInfra.Description("New issue title"),
		),
		mcpInfra.WithString("body",
			mcpInfra.Description("New issue body"),
		),
		mcpInfra.WithString("state",
			mcpInfra.Description("State of the issue: open or closed"),
			mcpInfra.Enum("open", "closed"),
		),
		mcpInfra.WithArray("labels",
			mcpInfra.Description("New labels for the issue"),
		),
		mcpInfra.WithArray("assignees",
			mcpInfra.Description("New assignees for the issue"),
		),
	)

	mcpInfra.AddTool(s, updateIssueTool, handler.handleToUpdateIssue)

	// ツール4: イシューコメントの追加
	addIssueCommentTool := mcpInfra.NewTool("add_issue_comment",
		mcpInfra.WithDescription("Add a comment to an existing issue"),
		mcpInfra.WithString("owner",
			mcpInfra.Required(),
			mcpInfra.Description("Repository owner"),
		),
		mcpInfra.WithString("repo",
			mcpInfra.Required(),
			mcpInfra.Description("Repository name"),
		),
		mcpInfra.WithNumber("issue_number",
			mcpInfra.Required(),
			mcpInfra.Description("Issue number"),
		),
		mcpInfra.WithString("body",
			mcpInfra.Required(),
			mcpInfra.Description("Comment body"),
		),
	)

	mcpInfra.AddTool(s, addIssueCommentTool, handler.handleToAddIssueComment)

	return s
}
