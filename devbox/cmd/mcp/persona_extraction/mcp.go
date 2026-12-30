package persona_extraction

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/landmaster135/devbox/internal/mcp_infra_official/infrastructures/official"
	mcpinfra "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
	"github.com/landmaster135/devbox/internal/persona_extraction/domain"
	"github.com/landmaster135/devbox/internal/persona_extraction/usecases"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var mcpInfra = mcpinfra.NewService(nil).Official()

func handlePersonaExtraction(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args map[string]any
	if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
		return nil, err
	}
	result, err := usecases.NewPersonaService().HandleExtraction(args)
	if err != nil {
		return nil, err
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: result}}}, nil
}

func createPersonaTool() *mcp.Tool {
	t := official.NewTool("extract_personas", "キャラクターごとのペルソナ情報を構造化し、要約を生成します",
		official.Property{Name: "context", Type: "string", Description: "シナリオや作品の背景メモ"},
		official.Property{Name: "characters", Type: "array", Required: true, Description: "1人以上のキャラクター設定を含む配列", Items: domain.PersonaJSONSchema()})
	t.Annotations = &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true}
	return t
}

func BuildPersonaExtractionServer() {
	s := mcpInfra.NewServer("Persona Extraction", "0.1.0")
	err := mcpInfra.AddTool(s, createPersonaTool(), handlePersonaExtraction)
	if err == nil {
		err = mcpInfra.Run(context.Background(), s)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "persona extraction server error: %v\n", err)
		os.Exit(1)
	}
}
