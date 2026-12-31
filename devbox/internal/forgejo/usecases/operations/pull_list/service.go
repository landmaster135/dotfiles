package pull_list

import (
	"fmt"
	"strings"

	forgejo "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v3"
)

type Service struct {
	client   *forgejo.Client
	username string
}

func NewService(client *forgejo.Client, username string) *Service {
	return &Service{client: client, username: username}
}

func (s *Service) Execute(repo, state string, page, perPage int) ([]*forgejo.PullRequest, error) {
	if strings.TrimSpace(s.username) == "" || strings.TrimSpace(repo) == "" {
		return nil, fmt.Errorf("username and repo are required")
	}
	if state != "open" && state != "closed" && state != "all" {
		return nil, fmt.Errorf("invalid state: %s", state)
	}
	if page < 1 || perPage < 1 || perPage > 100 {
		return nil, fmt.Errorf("page must be positive and per_page must be between 1 and 100")
	}
	items, _, err := s.client.ListRepoPullRequests(s.username, repo, forgejo.ListPullRequestsOptions{
		ListOptions: forgejo.ListOptions{Page: page, PageSize: perPage}, State: forgejo.StateType(state),
	})
	if err != nil {
		return nil, fmt.Errorf("pull request 一覧の取得に失敗しました: %w", err)
	}
	if items == nil {
		items = []*forgejo.PullRequest{}
	}
	return items, nil
}
