package http_request

import (
	"context"
	"fmt"

	"github.com/landmaster135/devbox/internal/http_request/domain/models"
	interfaces "github.com/landmaster135/devbox/internal/http_request/interfaces"
	usecases "github.com/landmaster135/devbox/internal/http_request/usecases"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Mark3labs()

// #==============================================================#
// ##          Handlers                                          ##
// #==============================================================#
func handleHttpRequest(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	method, err := request.RequireString("method")
	if err != nil {
		return nil, err
	}

	url, err := request.RequireString("url")
	if err != nil {
		return nil, err
	}

	body := request.GetString("body", "")
	encoding := request.GetString("encoding", "auto")

	// 依存関係の注入
	apiRepo := interfaces.NewHTTPRepository()
	apiService := usecases.NewHTTPService(apiRepo)

	// ヘッダーの準備
	headers := make(map[string]string)

	var response *models.HTTPResponse
	if body != "" {
		// Content-Typeヘッダーを追加
		headers["Content-Type"] = "application/json"

		// リクエストを作成
		apiRequest := &models.HTTPRequest{
			URL:      url,
			Method:   method,
			Headers:  headers,
			Body:     []byte(body),
			Encoding: encoding,
		}

		// リクエストを送信
		response, err = apiRepo.SendRequest(apiRequest)
	} else {
		// JSONファイルなしでリクエストを送信（GETなど）
		response, err = apiService.SendRequestWithoutJSONFile(url, method, headers, encoding)
	}

	if err != nil {
		return nil, fmt.Errorf("HTTPリクエストの送信に失敗しました: %v", err)
	}

	// レスポンスを整形
	formattedResponse, err := apiService.FormatResponse(response)
	if err != nil {
		return nil, fmt.Errorf("レスポンスの整形に失敗しました: %v", err)
	}

	return mcpInfra.NewToolResultText(formattedResponse), nil
}

// #==============================================================#
// ##          Servers                                           ##
// #==============================================================#
func addPromptIntoServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	prompt := mcpInfra.NewPrompt("system_prompt_01",
		mcpInfra.WithPromptDescription("This is a prompt for the HTTP client."),
	)
	mcpInfra.AddPrompt(s, prompt, func(ctx context.Context, request mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for the HTTP client.",
			Messages: []mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: mcpInfra.NewTextContent("You use this great HTTP client well."),
				},
			},
		}, nil
	})
	return s
}

func setHttpRequestServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	tool := mcpInfra.NewTool("http_request",
		mcpInfra.WithDescription("Make HTTP requests to external APIs"),
		mcpInfra.WithString("method",
			mcpInfra.Required(),
			mcpInfra.Description("HTTP method to use"),
			mcpInfra.Enum("GET", "POST", "PUT", "DELETE"),
		),
		mcpInfra.WithString("url",
			mcpInfra.Required(),
			mcpInfra.Description("URL to send the request to"),
			mcpInfra.Pattern("^https?://.*"),
		),
		mcpInfra.WithString("body",
			mcpInfra.Description("Request body (for POST/PUT)"),
		),
		mcpInfra.WithString("encoding",
			mcpInfra.Description("Character encoding (shift_jis, utf-8, euc-jp, auto)"),
		),
	)
	mcpInfra.AddTool(s, tool, handleHttpRequest)
	return s
}

func createHTTPRequestServer() *mcpInfraUsecases.MCPServer {
	s := mcpInfra.NewMCPServer(
		"HTTP requestor",
		"1.0.0",
		mcpInfra.WithResourceCapabilities(true, true),
		mcpInfra.WithPromptCapabilities(true),
		mcpInfra.WithLogging(),
	)
	s = setHttpRequestServer(s)
	s = addPromptIntoServer(s)
	return s
}

func BuildMcpServer() {
	s := createHTTPRequestServer()
	if err := mcpInfra.ServeStdio(s); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
