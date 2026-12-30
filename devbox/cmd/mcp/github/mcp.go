package github

import (
	"context"
	"fmt"
	"os"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Official()

func createGitHubServer() (*mcpInfraUsecases.Server, error) {
	token := os.Getenv("GITHUB_PERSONAL_ACCESS_TOKEN")
	if token == "" {
		fmt.Fprintln(os.Stderr, "Warning: GITHUB_PERSONAL_ACCESS_TOKEN environment variable not set. API rate limits will be restricted.")
	}
	s := mcpInfra.NewServer("GitHub API Server", "1.0.0")
	for _, register := range []func(string, *mcpInfraUsecases.Server) (*mcpInfraUsecases.Server, error){
		setGitHubIssueServer,
		setGitHubPullRequestServer,
		setGitHubRepositoryServer,
		setGitHubGlobalServer,
	} {
		if _, err := register(token, s); err != nil {
			return nil, err
		}
	}
	mcpInfra.AddPrompt(s, &mcpInfraUsecases.Prompt{
		Name:        "system_prompt_01",
		Description: "This is a prompt for the GitHub client.",
	}, func(context.Context, *mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for the GitHub client.",
			Messages: []*mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: &mcpInfraUsecases.TextContent{Text: "You use this great GitHub client well."},
				},
			},
		}, nil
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
