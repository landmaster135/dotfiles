package github

import (
	"context"

	"github.com/landmaster135/devbox/internal/github/usecases"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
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
func (h *IssueHandler) handleToCreateIssue(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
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

	body := getString(request, "body", "")

	// 配列パラメータを取得
	args := getArguments(request)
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

	return textResult(result), nil
}

// handleToListIssues はリポジトリのイシュー一覧を取得して、結果をJSON形式で返します
func (h *IssueHandler) handleToListIssues(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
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
	perPage := getInt(request, "per_page", 30)
	page := getInt(request, "page", 1)
	issueNumber := getInt(request, "issue_number", 0)

	result, err := h.issueService.HandleToListIssues(owner, repo, state, sort, direction, perPage, page, issueNumber)
	if err != nil {
		return nil, err
	}

	return textResult(result), nil
}

// handleToUpdateIssue は既存のイシューを更新して、結果をJSON形式で返します
func (h *IssueHandler) handleToUpdateIssue(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := requiredString(request, "owner")
	if err != nil {
		return nil, err
	}

	repo, err := requiredString(request, "repo")
	if err != nil {
		return nil, err
	}

	issueNumber := getInt(request, "issue_number", 0)
	title := getString(request, "title", "")
	body := getString(request, "body", "")
	state := getString(request, "state", "")

	// 配列パラメータを取得
	args := getArguments(request)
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

	return textResult(result), nil
}

// handleToAddIssueComment はイシューにコメントを追加して、結果をJSON形式で返します
func (h *IssueHandler) handleToAddIssueComment(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	owner, err := requiredString(request, "owner")
	if err != nil {
		return nil, err
	}

	repo, err := requiredString(request, "repo")
	if err != nil {
		return nil, err
	}

	issueNumber := getInt(request, "issue_number", 0)

	body, err := requiredString(request, "body")
	if err != nil {
		return nil, err
	}

	result, err := h.issueService.HandleToAddIssueComment(owner, repo, issueNumber, body)
	if err != nil {
		return nil, err
	}

	return textResult(result), nil
}

// setGitHubIssueServer は受け取ったMCPサーバにGitHub用のツールを付与して、そのMCPサーバを返します。
func setGitHubIssueServer(token string, s *mcpInfraUsecases.Server) (*mcpInfraUsecases.Server, error) {
	// IssueHandlerを初期化
	handler := NewIssueHandler(token)

	// ツール1: イシューの作成
	createIssueTool := mcpInfra.NewTool(
		"create_issue",
		"Create a new issue in a GitHub repository",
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
			Description: "Issue title",
		},
		mcpInfraUsecases.Property{
			Name:        "body",
			Type:        "string",
			Required:    false,
			Description: "Issue body",
		},
		mcpInfraUsecases.Property{
			Name:        "labels",
			Type:        "array",
			Required:    false,
			Description: "Issue labels",
			Items:       map[string]any{"type": "string"},
		},
		mcpInfraUsecases.Property{
			Name:        "assignees",
			Type:        "array",
			Required:    false,
			Description: "Users to assign to this issue",
			Items:       map[string]any{"type": "string"},
		},
	)
	if err := mcpInfra.AddTool(s, createIssueTool, handler.handleToCreateIssue); err != nil {
		return nil, err
	}

	// ツール2: イシュー一覧の取得
	listIssuesTool := mcpInfra.NewTool(
		"list_issues",
		"List issues in a GitHub repository or get a specific issue by number",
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
			Description: "Issue state: open, closed, or all (default: open)",
			Enum:        []string{"open", "closed", "all"},
		},
		mcpInfraUsecases.Property{
			Name:        "sort",
			Type:        "string",
			Required:    false,
			Description: "Sort field: created, updated, or comments (default: created)",
			Enum:        []string{"created", "updated", "comments"},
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
			Name:        "issue_number",
			Type:        "integer",
			Required:    false,
			Description: "Issue number for getting a specific issue (optional)",
		},
	)
	if err := mcpInfra.AddTool(s, listIssuesTool, handler.handleToListIssues); err != nil {
		return nil, err
	}

	// ツール3: イシューの更新
	updateIssueTool := mcpInfra.NewTool(
		"update_issue",
		"Update an existing issue in a GitHub repository",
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
			Name:        "issue_number",
			Type:        "integer",
			Required:    true,
			Description: "Issue number",
		},
		mcpInfraUsecases.Property{
			Name:        "title",
			Type:        "string",
			Required:    false,
			Description: "New issue title",
		},
		mcpInfraUsecases.Property{
			Name:        "body",
			Type:        "string",
			Required:    false,
			Description: "New issue body",
		},
		mcpInfraUsecases.Property{
			Name:        "state",
			Type:        "string",
			Required:    false,
			Description: "State of the issue: open or closed",
			Enum:        []string{"open", "closed"},
		},
		mcpInfraUsecases.Property{
			Name:        "labels",
			Type:        "array",
			Required:    false,
			Description: "New labels for the issue",
			Items:       map[string]any{"type": "string"},
		},
		mcpInfraUsecases.Property{
			Name:        "assignees",
			Type:        "array",
			Required:    false,
			Description: "New assignees for the issue",
			Items:       map[string]any{"type": "string"},
		},
	)

	if err := mcpInfra.AddTool(s, updateIssueTool, handler.handleToUpdateIssue); err != nil {
		return nil, err
	}

	// ツール4: イシューコメントの追加
	addIssueCommentTool := mcpInfra.NewTool(
		"add_issue_comment",
		"Add a comment to an existing issue",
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
			Name:        "issue_number",
			Type:        "integer",
			Required:    true,
			Description: "Issue number",
		},
		mcpInfraUsecases.Property{
			Name:        "body",
			Type:        "string",
			Required:    true,
			Description: "Comment body",
		},
	)

	if err := mcpInfra.AddTool(s, addIssueCommentTool, handler.handleToAddIssueComment); err != nil {
		return nil, err
	}

	return s, nil
}
