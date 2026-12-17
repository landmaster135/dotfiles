package service_implementing_viewer

import (
	"context"
	"fmt"
	"strings"

	usecases "github.com/landmaster135/devbox/internal/service_implementing_viewer/usecases"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Mark3labs()

func handleGetServiceImplementingStatus(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	rootDir, err := request.RequireString("root_dir")
	if err != nil {
		return nil, err
	}

	targetDirsStr, err := request.RequireString("target_dirs")
	if err != nil {
		return nil, err
	}

	operation, err := request.RequireString("operation")
	if err != nil {
		return nil, err
	}

	// target_dirsをカンマ区切りで分割
	targetDirs := parseTargetDirs(targetDirsStr)
	if len(targetDirs) == 0 {
		return nil, fmt.Errorf("target_dirsが空です")
	}

	if operation != "output" {
		return nil, fmt.Errorf("未対応のoperationです: %s", operation)
	}

	// ServiceImplementingViewerServiceを初期化
	service := usecases.NewServiceImplementingViewerService(rootDir, targetDirs)
	result, _, err := service.GetServiceImplementingStatus()
	if err != nil {
		return nil, fmt.Errorf("サービス実装状況の取得に失敗しました: %v", err)
	}

	return mcpInfra.NewToolResultText(result), nil
}

// parseTargetDirs はカンマ区切りの文字列をスライスに変換する
func parseTargetDirs(targetDirs string) []string {
	if targetDirs == "" {
		return []string{}
	}

	dirs := strings.Split(targetDirs, ",")
	result := make([]string, 0, len(dirs))
	for _, dir := range dirs {
		trimmed := strings.TrimSpace(dir)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func addPromptIntoServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	prompt := mcpInfra.NewPrompt("system_prompt_01",
		mcpInfra.WithPromptDescription("This is a service implementing viewer prompt"),
	)
	mcpInfra.AddPrompt(s, prompt, func(ctx context.Context, request mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for service implementing viewer.",
			Messages: []mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: mcpInfra.NewTextContent("You use this service implementing viewer well."),
				},
			},
		}, nil
	})
	return s
}

func BuildServiceImplementingViewerServer() {
	s := mcpInfra.NewMCPServer(
		"Service Implementing Viewer",
		"1.0.0",
		mcpInfra.WithResourceCapabilities(true, true),
		mcpInfra.WithPromptCapabilities(true),
		mcpInfra.WithLogging(),
	)

	getServiceImplementingStatusTool := mcpInfra.NewTool("get_service_implementing_status",
		mcpInfra.WithDescription("Get service implementation status across different directories"),
		mcpInfra.WithString("operation",
			mcpInfra.Required(),
			mcpInfra.Description("Operation to execute (output)"),
		),
		mcpInfra.WithString("root_dir",
			mcpInfra.Required(),
			mcpInfra.Description("Absolute path to the root directory"),
		),
		mcpInfra.WithString("target_dirs",
			mcpInfra.Required(),
			mcpInfra.Description("Target directories to check (comma-separated)"),
		),
	)
	mcpInfra.AddTool(s, getServiceImplementingStatusTool, handleGetServiceImplementingStatus)

	// プロンプト
	s = addPromptIntoServer(s)

	if err := mcpInfra.ServeStdio(s); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
