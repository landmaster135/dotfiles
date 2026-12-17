package persona_extraction

import (
	"context"
	"fmt"
	"os"

	"github.com/landmaster135/devbox/internal/persona_extraction/domain"
	usecases "github.com/landmaster135/devbox/internal/persona_extraction/usecases"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Mark3labs()

const toolVersion = "0.1.0"

func handlePersonaExtraction(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	svc := usecases.NewPersonaService()
	result, err := svc.HandleExtraction(request.GetArguments())
	if err != nil {
		return nil, err
	}
	return mcpInfra.NewToolResultText(result), nil
}

func createPersonaTool() mcpInfraUsecases.Tool {
	return mcpInfra.NewTool(
		"extract_personas",
		mcpInfra.WithDescription("キャラクターごとのペルソナ情報を構造化し、要約を生成します"),
		mcpInfra.WithString(
			"context",
			mcpInfra.Description("シナリオや作品の背景メモ"),
		),
		mcpInfra.WithArray(
			"characters",
			mcpInfra.Required(),
			mcpInfra.Description("1人以上のキャラクター設定を含む配列"),
			mcpInfra.Items(domain.PersonaJSONSchema()),
		),
		mcpInfra.WithReadOnlyHintAnnotation(true),
		mcpInfra.WithIdempotentHintAnnotation(true),
	)
}

func BuildPersonaExtractionServer() {
	s := mcpInfra.NewMCPServer(
		"Persona Extraction",
		toolVersion,
		mcpInfra.WithResourceCapabilities(false, false),
		mcpInfra.WithPromptCapabilities(false),
		mcpInfra.WithLogging(),
	)

	mcpInfra.AddTool(s, createPersonaTool(), handlePersonaExtraction)

	if err := mcpInfra.ServeStdio(s); err != nil {
		fmt.Fprintf(os.Stderr, "persona extraction server error: %v\n", err)
	}
}
