package plan

import (
	"context"
	"fmt"
	"os"

	usecases "github.com/landmaster135/devbox/internal/plan/usecases"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Mark3labs()

const (
	toolVersion = "0.1.0"
)

func handlePlanUpdate(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	args := request.GetArguments()

	service := usecases.NewPlanService()
	summary, err := service.HandleUpdatePlan(args)
	if err != nil {
		return nil, fmt.Errorf("プランの処理に失敗しました: %w", err)
	}

	return mcpInfra.NewToolResultText(summary), nil
}

func createPlanTool() mcpInfraUsecases.Tool {
	return mcpInfra.NewTool("update_plan",
		mcpInfra.WithDescription(`Structured planning helper. Use this to send your current multi-step plan to the client UI so the user can track progress.`),
		mcpInfra.WithString("explanation",
			mcpInfra.Description("Optional narrative that summarizes the approach."),
		),
		mcpInfra.WithArray("plan",
			mcpInfra.Required(),
			mcpInfra.Description("List of plan items (objects with step + status fields). Allowed statuses: pending, in_progress, completed. At most one item may be in_progress."),
			mcpInfra.Items(usecases.PlanItemJSONSchema()),
		),
		mcpInfra.WithReadOnlyHintAnnotation(true),
		mcpInfra.WithIdempotentHintAnnotation(true),
	)
}

func BuildPlanServer() {
	s := mcpInfra.NewMCPServer(
		"Plan Tool Server",
		toolVersion,
		mcpInfra.WithResourceCapabilities(false, false),
		mcpInfra.WithPromptCapabilities(false),
		mcpInfra.WithLogging(),
	)

	mcpInfra.AddTool(s, createPlanTool(), handlePlanUpdate)

	if err := mcpInfra.ServeStdio(s); err != nil {
		fmt.Fprintf(os.Stderr, "Plan server error: %v\n", err)
	}
}
