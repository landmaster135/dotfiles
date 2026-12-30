package usecases

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	forgejo "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v3"

	gitInfra "github.com/landmaster135/devbox/internal/forgejo/infrastructures/git"
	issueList "github.com/landmaster135/devbox/internal/forgejo/usecases/operations/issue_list"
	pullCreate "github.com/landmaster135/devbox/internal/forgejo/usecases/operations/pull_create"
	pullList "github.com/landmaster135/devbox/internal/forgejo/usecases/operations/pull_list"
	repoList "github.com/landmaster135/devbox/internal/forgejo/usecases/operations/repo_list"
)

const (
	defaultHTTPTimeout = 30 * time.Second
	pullsPageSize      = 100
)

// ServiceOptions はForgejoサービス作成時の依存を保持します。
type ServiceOptions struct {
	Host              string
	Username          string
	Token             string
	HTTPClient        *http.Client
	GitBranchProvider GitBranchProvider
	// ReposWorkers はrepo list 取得時の同時実行ワーカー数です。
	ReposWorkers int
}

// Service はForgejo処理を担当します。
type Service struct {
	client            *forgejo.Client
	host              string
	username          string
	token             string
	httpClient        *http.Client
	reposWorkers      int
	gitBranchProvider GitBranchProvider
}

// GitBranchProvider はリポジトリの現在のブランチ名を取得します。
type GitBranchProvider interface {
	GetCurrentBranchFromPath(path string) (string, error)
}

var (
	newRepoListOperation = func(dependencies repoListDependencies) repoListOperation {
		return repoList.NewService(repoList.Options{
			Client:       dependencies.Client,
			Host:         dependencies.Host,
			Username:     dependencies.Username,
			Token:        dependencies.Token,
			HTTPClient:   dependencies.HTTPClient,
			ReposWorkers: dependencies.ReposWorkers,
		})
	}
	newIssueListOperation = func(dependencies issueListDependencies) issueListOperation {
		return issueList.NewService(issueList.Options{
			Client:   dependencies.Client,
			Username: dependencies.Username,
		})
	}
)

// NewService はForgejo用Serviceを作成します。
func NewService(options ServiceOptions) (*Service, error) {
	host := normalizeHost(options.Host)
	if host == "" {
		return nil, fmt.Errorf("host is required")
	}
	client := &http.Client{Timeout: defaultHTTPTimeout}
	if options.HTTPClient != nil {
		client = options.HTTPClient
	}

	forgejoClient, err := forgejo.NewClient(
		host,
		forgejo.SetHTTPClient(client),
		forgejo.SetToken(options.Token),
		forgejo.SetForgejoVersion(""),
	)
	if err != nil {
		return nil, err
	}

	branchProvider := options.GitBranchProvider
	if branchProvider == nil {
		branchProvider = &gitInfra.Provider{}
	}
	return &Service{
		client:            forgejoClient,
		host:              host,
		username:          strings.TrimSpace(options.Username),
		token:             options.Token,
		httpClient:        client,
		reposWorkers:      options.ReposWorkers,
		gitBranchProvider: branchProvider,
	}, nil
}

// ListRepos はリポジトリ一覧を取得します。
func (s *Service) ListRepos() ([]RepoRecord, error) {
	operation := newRepoListOperation(repoListDependencies{
		Client:       s.client,
		Host:         s.host,
		Username:     s.username,
		Token:        s.token,
		HTTPClient:   s.httpClient,
		ReposWorkers: s.reposWorkers,
	})
	return operation.Execute()
}

// ListIssues は issue 一覧を取得します。
func (s *Service) ListIssues() ([]IssueRecord, error) {
	operation := newIssueListOperation(issueListDependencies{
		Client:   s.client,
		Username: s.username,
	})
	return operation.Execute()
}

// CheckConnection は Forgejo のバージョン API に接続できるか確認します。
func (s *Service) CheckConnection() bool {
	host, err := url.Parse(s.host)
	if err != nil || host.Scheme == "" || host.Host == "" || host.RawQuery != "" || host.ForceQuery || host.Fragment != "" {
		return false
	}
	host.User = nil
	httpClient := *s.httpClient
	httpClient.Jar = nil
	client, err := forgejo.NewClient(host.String(), forgejo.SetHTTPClient(&httpClient), forgejo.SetForgejoVersion(""))
	if err != nil {
		return false
	}
	version, _, err := client.ServerVersion()
	return err == nil && strings.TrimSpace(version) != ""
}

// ListPullRequests は指定リポジトリの PR を取得します。
func (s *Service) ListPullRequests(repo, state string, page, perPage int) (json.RawMessage, error) {
	items, err := pullList.NewService(s.client, s.username).Execute(repo, state, page, perPage)
	if err != nil {
		return nil, err
	}
	return json.Marshal(items)
}

// CreatePullRequest は指定リポジトリに PR を作成します。
func (s *Service) CreatePullRequest(repo, title, head, base, body string) (json.RawMessage, error) {
	item, err := pullCreate.NewService(s.client, s.username).Execute(repo, title, head, base, body)
	if err != nil {
		return nil, err
	}
	return json.Marshal(item)
}

// CreatePullRequestWithCurrentBranch は現在のブランチを使用して PR を作成します。
func (s *Service) CreatePullRequestWithCurrentBranch(repo, title, base, body, repoPath string) (json.RawMessage, error) {
	branch, err := s.gitBranchProvider.GetCurrentBranchFromPath(repoPath)
	if err != nil {
		return nil, fmt.Errorf("failed to get current branch: %w", err)
	}
	return s.CreatePullRequest(repo, title, branch, base, body)
}

func normalizeHost(host string) string {
	host = strings.TrimSpace(host)
	if host == "" {
		return ""
	}
	if !strings.Contains(host, "://") {
		host = "https://" + host
	}
	return strings.TrimRight(host, "/")
}
