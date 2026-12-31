package pull_create

import (
	"fmt"
	"strings"

	forgejo "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v3"
	"github.com/landmaster135/devbox/internal/utils/pull_reuqest_body"
)

type Service struct {
	client   *forgejo.Client
	username string
}

func NewService(client *forgejo.Client, username string) *Service {
	return &Service{client: client, username: username}
}

func (s *Service) Execute(repo, title, head, base, body string) (*forgejo.PullRequest, error) {
	for name, value := range map[string]string{"username": s.username, "repo": repo, "title": title, "head": head, "base": base} {
		if strings.TrimSpace(value) == "" {
			return nil, fmt.Errorf("%s is required", name)
		}
	}
	pr, _, err := s.client.CreatePullRequest(s.username, repo, forgejo.CreatePullRequestOption{Title: title, Head: head, Base: base, Body: pull_request_body.Format(body)})
	if err != nil {
		return nil, fmt.Errorf("pull request の作成に失敗しました: %w", err)
	}
	return pr, nil
}
