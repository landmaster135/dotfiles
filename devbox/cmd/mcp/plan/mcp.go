package plan

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
	"github.com/landmaster135/devbox/internal/plan/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Official()

func handlePlanUpdate(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	var args map[string]any
	if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
		return nil, err
	}
	summary, err := usecases.NewPlanService().HandleUpdatePlan(args)
	if err != nil {
		return nil, fmt.Errorf("プランの処理に失敗しました: %w", err)
	}
	return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: summary}}}, nil
}

func createPlanTool() *mcpInfraUsecases.Tool {
	t := mcpInfra.NewTool(
		"update_plan",
		"Structured planning helper. Use this to send your current multi-step plan to the client UI so the user can track progress.",
		mcpInfraUsecases.Property{
			Name:        "explanation",
			Type:        "string",
			Description: "Optional narrative that summarizes the approach.",
		},
		mcpInfraUsecases.Property{
			Name:        "plan",
			Type:        "array",
			Required:    true,
			Description: "List of plan items (objects with step + status fields). Allowed statuses: pending, in_progress, completed. At most one item may be in_progress.",
			Items:       usecases.PlanItemJSONSchema(),
		},
	)
	t.Annotations = &mcpInfraUsecases.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true}
	return t
}

func BuildPlanServer() {
	s := mcpInfra.NewServer("Plan Tool Server", "0.1.0")
	err := mcpInfra.AddTool(s, createPlanTool(), handlePlanUpdate)
	if err == nil {
		err = mcpInfra.Run(context.Background(), s)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Plan server error: %v\n", err)
		os.Exit(1)
	}
}
