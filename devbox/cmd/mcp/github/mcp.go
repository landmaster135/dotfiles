package github

import (
	"context"
	"fmt"
	"os"

	mcpinfra "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var mcpInfra = mcpinfra.NewService(nil).Official()

func createGitHubServer() (*mcp.Server, error) {
	token := os.Getenv("GITHUB_PERSONAL_ACCESS_TOKEN")
	if token == "" {
		fmt.Fprintln(os.Stderr, "Warning: GITHUB_PERSONAL_ACCESS_TOKEN environment variable not set. API rate limits will be restricted.")
	}
	s := mcpInfra.NewServer("GitHub API Server", "1.0.0")
	for _, register := range []func(string, *mcp.Server) (*mcp.Server, error){setGitHubIssueServer, setGitHubPullRequestServer, setGitHubRepositoryServer, setGitHubGlobalServer} {
		if _, err := register(token, s); err != nil {
			return nil, err
		}
	}
	mcpInfra.AddPrompt(s, &mcp.Prompt{Name: "system_prompt_01", Description: "This is a prompt for the GitHub client."}, func(context.Context, *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		return &mcp.GetPromptResult{Description: "System prompt for the GitHub client.", Messages: []*mcp.PromptMessage{{Role: mcpinfra.RoleAssistant, Content: &mcp.TextContent{Text: "You use this great GitHub client well."}}}}, nil
	})
	return s, nil
}

func BuildGitHubServer() {
	s, err := createGitHubServer()
	if err == nil {
		err = mcpInfra.Run(context.Background(), s)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
