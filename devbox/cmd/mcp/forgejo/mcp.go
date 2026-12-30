package forgejo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	envloader "github.com/landmaster135/devbox/internal/env_loader"
	usecases "github.com/landmaster135/devbox/internal/forgejo/usecases"
	mcp "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
)

var adapter = mcp.NewService(nil).Adapter()

type forgejoService interface {
	CheckConnection() bool
	ListIssues() ([]usecases.IssueRecord, error)
	ListPullRequests(string, string, int, int) (json.RawMessage, error)
	CreatePullRequest(string, string, string, string, string) (json.RawMessage, error)
	CreatePullRequestWithCurrentBranch(string, string, string, string, string) (json.RawMessage, error)
}

func createServer(service forgejoService) (*mcp.Server, error) {
	s := adapter.NewServer("Forgejo API Server", "1.0.0")
	str := func(name, description string, required bool) mcp.Property {
		return mcp.Property{Name: name, Type: "string", Description: description, Required: required}
	}
	one := float64(1)
	tools := []struct {
		tool    *mcp.Tool
		handler mcp.ToolHandler
	}{
		{adapter.NewTool("check_connection", "Check whether the configured Forgejo version API is reachable"), func(_ context.Context, _ *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return result(struct {
				Connected bool `json:"connected"`
			}{Connected: service.CheckConnection()}, nil)
		}},
		{adapter.NewTool("list_issues", "List issues in the configured user's repositories"), func(_ context.Context, _ *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			value, err := service.ListIssues()
			return result(value, err)
		}},
		{adapter.NewTool("list_pull_requests", "List pull requests in a repository owned by the configured user",
			str("repo", "Repository name", true),
			mcp.Property{Name: "state", Type: "string", Description: "open, closed, or all (default: open)", Enum: []string{"open", "closed", "all"}},
			mcp.Property{Name: "page", Type: "integer", Description: "Page number (default: 1)", Minimum: &one},
			mcp.Property{Name: "per_page", Type: "integer", Description: "Results per page (default: 30, maximum: 100)", Minimum: &one},
		), func(_ context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			args := struct {
				Repo    string `json:"repo"`
				State   string `json:"state"`
				Page    int    `json:"page"`
				PerPage int    `json:"per_page"`
			}{State: "open", Page: 1, PerPage: 30}
			if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
				return nil, err
			}
			value, err := service.ListPullRequests(args.Repo, args.State, args.Page, args.PerPage)
			return result(value, err)
		}},
		{adapter.NewTool("create_pull_request", "Create a pull request in a repository owned by the configured user",
			str("repo", "Repository name", true), str("title", "Pull request title", true), str("head", "Source branch", true), str("base", "Target branch", true), str("body", "Pull request body", false),
		), func(_ context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			var args struct {
				Repo  string `json:"repo"`
				Title string `json:"title"`
				Head  string `json:"head"`
				Base  string `json:"base"`
				Body  string `json:"body"`
			}
			if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
				return nil, err
			}
			value, err := service.CreatePullRequest(args.Repo, args.Title, args.Head, args.Base, args.Body)
			return result(value, err)
		}},
		{adapter.NewTool("create_pull_request_with_current_branch", "Create a pull request using the current branch of a local Git repository",
			str("repo", "Repository name", true), str("title", "Pull request title", true), str("base", "Target branch", true), str("repo_path", "Absolute path to the local Git repository", true), str("body", "Pull request body", false),
		), func(_ context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			var args struct {
				Repo     string `json:"repo"`
				Title    string `json:"title"`
				Base     string `json:"base"`
				RepoPath string `json:"repo_path"`
				Body     string `json:"body"`
			}
			decoder := json.NewDecoder(bytes.NewReader(request.Params.Arguments))
			decoder.DisallowUnknownFields()
			if err := decoder.Decode(&args); err != nil {
				return nil, err
			}
			value, err := service.CreatePullRequestWithCurrentBranch(args.Repo, args.Title, args.Base, args.Body, args.RepoPath)
			return result(value, err)
		}},
	}
	for _, item := range tools {
		if err := adapter.AddTool(s, item.tool, item.handler); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func result(value any, err error) (*mcp.CallToolResult, error) {
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(data)}}}, nil
}

func BuildForgejoServer() {
	values, err := envloader.Load([]string{"FORGEJO_HOST", "FORGEJO_USERNAME", "FORGEJO_TOKEN"})
	if err == nil {
		for _, key := range []string{"FORGEJO_HOST", "FORGEJO_USERNAME", "FORGEJO_TOKEN"} {
			if strings.TrimSpace(values[key]) == "" {
				err = fmt.Errorf("%s is required", key)
				break
			}
		}
	}
	if err == nil {
		var service *usecases.Service
		service, err = usecases.NewService(usecases.ServiceOptions{Host: values["FORGEJO_HOST"], Username: values["FORGEJO_USERNAME"], Token: values["FORGEJO_TOKEN"]})
		if err == nil {
			var server *mcp.Server
			server, err = createServer(service)
			if err == nil {
				err = adapter.Run(context.Background(), server)
			}
		}
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Forgejo server error: %v\n", err)
		os.Exit(1)
	}
}
