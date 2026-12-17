package shell

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/landmaster135/devbox/internal/shell/domain"
	usecases "github.com/landmaster135/devbox/internal/shell/usecases"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Mark3labs()

func handleShellExecute(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	command, err := requireStringSlice(request, "command")
	if err != nil {
		return nil, err
	}
	if len(command) == 0 {
		return nil, fmt.Errorf("commandは1要素以上必要です")
	}

	workdir := request.GetString("workdir", "")
	if workdir == "" {
		workdir = request.GetString("cwd", "")
	}

	baseDir := request.GetString("base_dir", "")
	if baseDir == "" {
		baseDir = request.GetString("basedir", "")
	}
	if baseDir == "" {
		baseDir = os.Getenv("SHELL_BASE_DIRECTORY")
	}

	timeout := request.GetInt("timeout_ms", request.GetInt("timeout", 0))
	if timeout < 0 {
		return nil, fmt.Errorf("timeout_msは0以上で指定してください")
	}

	env, err := getEnvMap(request, "env")
	if err != nil {
		return nil, err
	}

	sandboxValue := request.GetString("sandbox_permissions", request.GetString("sandbox", string(domain.SandboxPermissionsUseDefault)))
	if sandboxValue == "" {
		sandboxValue = string(domain.SandboxPermissionsUseDefault)
	}
	sandbox, err := domain.ParseSandboxPermissions(sandboxValue)
	if err != nil {
		return nil, err
	}

	justification := request.GetString("justification", request.GetString("reason", ""))

	input := &usecases.ExecuteCommandInput{
		Command:            command,
		WorkDir:            workdir,
		BaseDir:            baseDir,
		TimeoutMs:          uint64(timeout),
		Env:                env,
		SandboxPermissions: sandbox,
		Justification:      justification,
	}

	service := usecases.NewShellService()
	result, err := service.ExecuteCommand(input)
	if err != nil {
		return nil, err
	}

	payload, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("結果のシリアライズに失敗しました: %w", err)
	}

	return mcpInfra.NewToolResultText(string(payload)), nil
}

func handleListDenied(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	service := usecases.NewShellService()
	commands := service.ListDeniedCommands()

	payload := map[string][]string{
		"commands": commands,
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return nil, err
	}

	return mcpInfra.NewToolResultText(string(data)), nil
}

func requireStringSlice(request mcpInfraUsecases.CallToolRequest, key string) ([]string, error) {
	raw, ok := request.GetArguments()[key]
	if !ok {
		return nil, fmt.Errorf("%sは必須です", key)
	}
	items, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("%sは文字列の配列で指定してください", key)
	}
	values := make([]string, 0, len(items))
	for i, v := range items {
		str, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("%s[%d]は文字列である必要があります", key, i)
		}
		values = append(values, str)
	}
	return values, nil
}

func getEnvMap(request mcpInfraUsecases.CallToolRequest, key string) (map[string]string, error) {
	raw, ok := request.GetArguments()[key]
	if !ok {
		return nil, nil
	}
	valueMap, ok := raw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("%sはオブジェクトで指定してください", key)
	}
	result := make(map[string]string, len(valueMap))
	for k, v := range valueMap {
		result[k] = fmt.Sprintf("%v", v)
	}
	return result, nil
}

func addPromptIntoServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	prompt := mcpInfra.NewPrompt("shell_prompt",
		mcpInfra.WithPromptDescription("Guardrails for shell operations"),
	)
	mcpInfra.AddPrompt(s, prompt, func(ctx context.Context, request mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for the shell executor.",
			Messages: []mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: mcpInfra.NewTextContent("Use shell_execute responsibly. Favor read-only commands unless escalation is justified."),
				},
			},
		}, nil
	})
	return s
}

func setShellTools(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	executeTool := mcpInfra.NewTool("execute",
		mcpInfra.WithDescription("Codex CLIのshellツール互換エクゼキュータ。command配列をそのままexecvpに渡して実行します。"),
		mcpInfra.WithArray("command",
			mcpInfra.Required(),
			mcpInfra.Description("execvpに渡すコマンドの配列"),
		),
		mcpInfra.WithString("workdir",
			mcpInfra.Description("作業ディレクトリ。未指定時はbase_dirもしくはカレントディレクトリ"),
		),
		mcpInfra.WithString("base_dir",
			mcpInfra.Description("ベースディレクトリ。未指定時は環境変数SHELL_BASE_DIRECTORYまたはカレント"),
		),
		mcpInfra.WithNumber("timeout_ms",
			mcpInfra.Description("ミリ秒単位のタイムアウト。0の場合は60秒"),
		),
		mcpInfra.WithNumber("timeout",
			mcpInfra.Description("timeout_msのエイリアス"),
		),
		mcpInfra.WithObject("env",
			mcpInfra.Description("KEY:VALUE形式の環境変数マップ"),
		),
		mcpInfra.WithString("sandbox_permissions",
			mcpInfra.Description("use_defaultまたはrequire_escalated"),
		),
		mcpInfra.WithString("justification",
			mcpInfra.Description("sandbox_permissions: require_escalated を設定した時の理由"),
		),
	)
	mcpInfra.AddTool(s, executeTool, handleShellExecute)

	deniedTool := mcpInfra.NewTool("list_denied_commands",
		mcpInfra.WithDescription("defaultDeniedCommandsに登録されている危険コマンド一覧を返します"),
	)
	mcpInfra.AddTool(s, deniedTool, handleListDenied)

	return s
}

func BuildShellServer() {
	s := mcpInfra.NewMCPServer(
		"Shell CLI Server",
		"1.0.0",
		mcpInfra.WithResourceCapabilities(true, true),
		mcpInfra.WithPromptCapabilities(true),
		mcpInfra.WithLogging(),
	)

	s = setShellTools(s)
	s = addPromptIntoServer(s)

	if err := mcpInfra.ServeStdio(s); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
	}
}
