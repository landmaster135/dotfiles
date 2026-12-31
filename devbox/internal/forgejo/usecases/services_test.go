package usecases

import (
	"errors"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"testing"

	testSupport "github.com/landmaster135/devbox/internal/forgejo/usecases/test_support"
)

type connectionTransportFunc func(*http.Request) (*http.Response, error)

func (f connectionTransportFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func TestService_CheckConnection(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
		want   bool
	}{
		{"reachable", 200, `{"version":"10.0.0"}`, true},
		{"unauthorized", 401, `{"message":"invalid token"}`, false},
		{"invalid response", 200, `not json`, false},
		{"null response", 200, `null`, false},
		{"empty response", 200, `{}`, false},
		{"unexpected error response", 200, `{"message":"unauthorized"}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server, called := testSupport.NewForgejoTestServer(map[string]testSupport.HandlerResponse{
				"GET /api/v1/version": {Status: tc.status, Body: tc.body},
			})
			defer server.Close()
			service, err := NewService(ServiceOptions{Host: server.URL, Username: "alice", Token: "secret", HTTPClient: server.Client()})
			if err != nil {
				t.Fatal(err)
			}
			if got := service.CheckConnection(); got != tc.want {
				t.Fatalf("CheckConnection() = %t, want %t", got, tc.want)
			}
			if !called("GET /api/v1/version") {
				t.Fatal("version endpoint was not requested")
			}
		})
	}
	t.Run("network error", func(t *testing.T) {
		client := &http.Client{Transport: connectionTransportFunc(func(*http.Request) (*http.Response, error) {
			return nil, errors.New("connection failed")
		})}
		service, err := NewService(ServiceOptions{Host: "https://forgejo.example", Username: "alice", Token: "secret", HTTPClient: client})
		if err != nil {
			t.Fatal(err)
		}
		if service.CheckConnection() {
			t.Fatal("CheckConnection() = true for network error")
		}
	})
	t.Run("does not send token or URL credentials", func(t *testing.T) {
		jar, err := cookiejar.New(nil)
		if err != nil {
			t.Fatal(err)
		}
		cookieURL, err := url.Parse("https://forgejo.example")
		if err != nil {
			t.Fatal(err)
		}
		jar.SetCookies(cookieURL, []*http.Cookie{{Name: "session", Value: "secret"}})
		client := &http.Client{Transport: connectionTransportFunc(func(request *http.Request) (*http.Response, error) {
			if request.Header.Get("Authorization") != "" || request.Header.Get("Cookie") != "" || request.URL.User != nil {
				t.Error("connection check sent credentials")
			}
			return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"version":"10.0.0"}`)), Request: request}, nil
		}), Jar: jar}
		service, err := NewService(ServiceOptions{Host: "https://user:password@forgejo.example", Username: "alice", Token: "invalid-token", HTTPClient: client})
		if err != nil {
			t.Fatal(err)
		}
		if !service.CheckConnection() {
			t.Fatal("CheckConnection() = false for reachable version API")
		}
	})
	for _, host := range []string{"https://forgejo.example?token=secret", "https://forgejo.example#fragment"} {
		t.Run("reject ambiguous host "+host, func(t *testing.T) {
			client := &http.Client{Transport: connectionTransportFunc(func(*http.Request) (*http.Response, error) {
				t.Error("connection check must not send a request")
				return nil, errors.New("unexpected request")
			})}
			service, err := NewService(ServiceOptions{Host: host, Username: "alice", Token: "secret", HTTPClient: client})
			if err != nil {
				t.Fatal(err)
			}
			if service.CheckConnection() {
				t.Fatal("CheckConnection() = true for ambiguous host")
			}
		})
	}
}

func TestNormalizeHost(t *testing.T) {
	if got := normalizeHost("example.com"); got != "https://example.com" {
		t.Fatalf("normalizeHost() = %q, want %q", got, "https://example.com")
	}
	if got := normalizeHost("https://example.com/"); got != "https://example.com" {
		t.Fatalf("normalizeHost() = %q, want %q", got, "https://example.com")
	}
}

func TestNewService_HostRequired(t *testing.T) {
	_, err := NewService(ServiceOptions{
		Host: "",
	})
	if err == nil {
		t.Fatal("NewService() error = nil, want error")
	}
}

func TestListRepos_DelegatesToOperation(t *testing.T) {
	oldFactory := newRepoListOperation
	defer func() { newRepoListOperation = oldFactory }()

	expected := []RepoRecord{{Name: "repo1"}}
	newRepoListOperation = func(dependencies repoListDependencies) repoListOperation {
		return repoListOperationMock{
			execute: func() ([]RepoRecord, error) {
				if dependencies.ReposWorkers != 3 {
					t.Fatalf("ReposWorkers = %d, want 3", dependencies.ReposWorkers)
				}
				return expected, nil
			},
		}
	}

	service := &Service{reposWorkers: 3}
	got, err := service.ListRepos()
	if err != nil {
		t.Fatalf("ListRepos() error = %v", err)
	}
	if len(got) != 1 || got[0].Name != "repo1" {
		t.Fatalf("ListRepos() = %#v, want %#v", got, expected)
	}
}

func TestListIssues_DelegatesToOperation(t *testing.T) {
	oldFactory := newIssueListOperation
	defer func() { newIssueListOperation = oldFactory }()

	expectedErr := errors.New("boom")
	newIssueListOperation = func(_ issueListDependencies) issueListOperation {
		return issueListOperationMock{
			execute: func() ([]IssueRecord, error) {
				return nil, expectedErr
			},
		}
	}

	service := &Service{}
	_, err := service.ListIssues()
	if !errors.Is(err, expectedErr) {
		t.Fatalf("ListIssues() error = %v, want %v", err, expectedErr)
	}
}

type repoListOperationMock struct {
	execute func() ([]RepoRecord, error)
}

func (m repoListOperationMock) Execute() ([]RepoRecord, error) {
	return m.execute()
}

type issueListOperationMock struct {
	execute func() ([]IssueRecord, error)
}

func (m issueListOperationMock) Execute() ([]IssueRecord, error) {
	return m.execute()
}
