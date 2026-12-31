package github

import (
	"encoding/json"
	"fmt"
	"net/http"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
)

// HTTPClient インターフェースを定義
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// GitHubClient 構造体を修正（テスト用）
type GitHubClient struct {
	httpClient HTTPClient
	token      string
}

// NewGitHubClient は新しいGitHubクライアントを作成します
func NewGitHubClient(token string) *GitHubClient {
	return &GitHubClient{
		httpClient: &http.Client{},
		token:      token,
	}
}

// GitHubError はGitHub APIからのエラーを表します
type GitHubError struct {
	Message          string `json:"message"`
	DocumentationURL string `json:"documentation_url"`
	StatusCode       int
}

func (e *GitHubError) Error() string {
	return fmt.Sprintf("GitHub API Error: %s (Status: %d)", e.Message, e.StatusCode)
}

// ヘルパー関数: 結果をJSON形式で返却
func returnJSONResult(result interface{}) (*mcpInfraUsecases.CallToolResult, error) {
	jsonResult, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return nil, err
	}
	return textResult(string(jsonResult)), nil
}

func textResult(text string) *mcpInfraUsecases.CallToolResult {
	return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: text}}}
}
func getArguments(request *mcpInfraUsecases.CallToolRequest) map[string]any {
	var args map[string]any
	_ = json.Unmarshal(request.Params.Arguments, &args)
	return args
}
func requiredString(request *mcpInfraUsecases.CallToolRequest, key string) (string, error) {
	value, ok := getArguments(request)[key].(string)
	if !ok {
		return "", fmt.Errorf("required string %s missing or invalid", key)
	}
	return value, nil
}
func requiredInt(request *mcpInfraUsecases.CallToolRequest, key string) (int, error) {
	value, ok := getArguments(request)[key].(float64)
	if !ok {
		return 0, fmt.Errorf("required number %s missing or invalid", key)
	}
	return int(value), nil
}
func getString(request *mcpInfraUsecases.CallToolRequest, key, fallback string) string {
	if value, ok := getArguments(request)[key].(string); ok {
		return value
	}
	return fallback
}
func getInt(request *mcpInfraUsecases.CallToolRequest, key string, fallback int) int {
	if value, ok := getArguments(request)[key].(float64); ok {
		return int(value)
	}
	return fallback
}
func getBool(request *mcpInfraUsecases.CallToolRequest, key string, fallback bool) bool {
	if value, ok := getArguments(request)[key].(bool); ok {
		return value
	}
	return fallback
}
