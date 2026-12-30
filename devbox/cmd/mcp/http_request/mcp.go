package http_request

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/landmaster135/devbox/internal/http_request/domain/models"
	"github.com/landmaster135/devbox/internal/http_request/interfaces"
	usecases "github.com/landmaster135/devbox/internal/http_request/usecases"
	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Official()

func handleHttpRequest(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	args := struct {
		Method   string `json:"method"`
		URL      string `json:"url"`
		Body     string `json:"body"`
		Encoding string `json:"encoding"`
	}{Encoding: "auto"}
	if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
		return nil, err
	}
	repo := interfaces.NewHTTPRepository()
	service := usecases.NewHTTPService(repo)
	headers := make(map[string]string)
	var response *models.HTTPResponse
	var err error
	if args.Body != "" {
		headers["Content-Type"] = "application/json"
		response, err = repo.SendRequest(&models.HTTPRequest{
			URL:      args.URL,
			Method:   args.Method,
			Headers:  headers,
			Body:     []byte(args.Body),
			Encoding: args.Encoding,
		})
	} else {
		response, err = service.SendRequestWithoutJSONFile(args.URL, args.Method, headers, args.Encoding)
	}
	if err != nil {
		return nil, fmt.Errorf("HTTPリクエストの送信に失敗しました: %w", err)
	}
	result, err := service.FormatResponse(response)
	if err != nil {
		return nil, fmt.Errorf("レスポンスの整形に失敗しました: %w", err)
	}
	return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: result}}}, nil
}

func createHTTPRequestServer() (*mcpInfraUsecases.Server, error) {
	s := mcpInfra.NewServer("HTTP requestor", "1.0.0")
	tool := mcpInfra.NewTool(
		"http_request",
		"Make HTTP requests to external APIs",
		mcpInfraUsecases.Property{
			Name:        "method",
			Type:        "string",
			Required:    true,
			Description: "HTTP method to use",
			Enum:        []string{"GET", "POST", "PUT", "DELETE"},
		},
		mcpInfraUsecases.Property{
			Name:        "url",
			Type:        "string",
			Required:    true,
			Description: "URL to send the request to",
			Pattern:     "^https?://.*",
		},
		mcpInfraUsecases.Property{
			Name:        "body",
			Type:        "string",
			Description: "Request body (for POST/PUT)",
		},
		mcpInfraUsecases.Property{
			Name:        "encoding",
			Type:        "string",
			Description: "Character encoding (shift_jis, utf-8, euc-jp, auto)",
		},
	)
	if err := mcpInfra.AddTool(s, tool, handleHttpRequest); err != nil {
		return nil, err
	}
	mcpInfra.AddPrompt(s, &mcpInfraUsecases.Prompt{
		Name:        "system_prompt_01",
		Description: "This is a prompt for the HTTP client.",
	}, func(context.Context, *mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for the HTTP client.",
			Messages: []*mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: &mcpInfraUsecases.TextContent{Text: "You use this great HTTP client well."},
				},
			},
		}, nil
	})
	return s, nil
}

func BuildMcpServer() {
	s, err := createHTTPRequestServer()
	if err == nil {
		err = mcpInfra.Run(context.Background(), s)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
