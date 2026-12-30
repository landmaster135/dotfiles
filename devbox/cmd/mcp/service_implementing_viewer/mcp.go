package service_implementing_viewer

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/landmaster135/devbox/internal/mcp_infra_official/infrastructures/official"
	mcpinfra "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
	"github.com/landmaster135/devbox/internal/service_implementing_viewer/usecases"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var mcpInfra = mcpinfra.NewService(nil).Official()

func parseTargetDirs(value string) []string {
	var result []string
	for _, part := range strings.Split(value, ",") {
		if value := strings.TrimSpace(part); value != "" {
			result = append(result, value)
		}
	}
	return result
}

func handleGetServiceImplementingStatus(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		RootDir    string `json:"root_dir"`
		TargetDirs string `json:"target_dirs"`
		Operation  string `json:"operation"`
	}
	if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
		return nil, err
	}
	dirs := parseTargetDirs(args.TargetDirs)
	if len(dirs) == 0 {
		return nil, fmt.Errorf("target_dirsが空です")
	}
	if args.Operation != "output" {
		return nil, fmt.Errorf("未対応のoperationです: %s", args.Operation)
	}
	result, _, err := usecases.NewServiceImplementingViewerService(args.RootDir, dirs).GetServiceImplementingStatus()
	if err != nil {
		return nil, fmt.Errorf("サービス実装状況の取得に失敗しました: %w", err)
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: result}}}, nil
}

func createServer() (*mcp.Server, error) {
	s := mcpInfra.NewServer("Service Implementing Viewer", "1.0.0")
	tool := official.NewTool("get_service_implementing_status", "Get service implementation status across different directories",
		official.Property{Name: "operation", Type: "string", Required: true, Description: "Operation to execute (output)"},
		official.Property{Name: "root_dir", Type: "string", Required: true, Description: "Absolute path to the root directory"},
		official.Property{Name: "target_dirs", Type: "string", Required: true, Description: "Target directories to check (comma-separated)"})
	if err := mcpInfra.AddTool(s, tool, handleGetServiceImplementingStatus); err != nil {
		return nil, err
	}
	mcpInfra.AddPrompt(s, &mcp.Prompt{Name: "system_prompt_01", Description: "This is a service implementing viewer prompt"}, func(context.Context, *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		return &mcp.GetPromptResult{Description: "System prompt for service implementing viewer.", Messages: []*mcp.PromptMessage{{Role: mcpinfra.RoleAssistant, Content: &mcp.TextContent{Text: "You use this service implementing viewer well."}}}}, nil
	})
	return s, nil
}

func BuildServiceImplementingViewerServer() {
	s, err := createServer()
	if err == nil {
		err = mcpInfra.Run(context.Background(), s)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
