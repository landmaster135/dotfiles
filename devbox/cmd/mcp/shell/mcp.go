package shell

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
	"github.com/landmaster135/devbox/internal/shell/domain"
	usecases "github.com/landmaster135/devbox/internal/shell/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Official()

func handleShellExecute(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	var args struct {
		Command            []string       `json:"command"`
		Workdir            string         `json:"workdir"`
		Cwd                string         `json:"cwd"`
		BaseDir            string         `json:"base_dir"`
		Basedir            string         `json:"basedir"`
		TimeoutMs          *int           `json:"timeout_ms"`
		Timeout            int            `json:"timeout"`
		Env                map[string]any `json:"env"`
		SandboxPermissions string         `json:"sandbox_permissions"`
		Sandbox            string         `json:"sandbox"`
		Justification      string         `json:"justification"`
		Reason             string         `json:"reason"`
	}
	if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
		return nil, err
	}
	if len(args.Command) == 0 {
		return nil, fmt.Errorf("commandは1要素以上必要です")
	}
	if args.Workdir == "" {
		args.Workdir = args.Cwd
	}
	if args.BaseDir == "" {
		args.BaseDir = args.Basedir
	}
	if args.BaseDir == "" {
		args.BaseDir = os.Getenv("SHELL_BASE_DIRECTORY")
	}
	timeout := args.Timeout
	if args.TimeoutMs != nil {
		timeout = *args.TimeoutMs
	}
	if timeout < 0 {
		return nil, fmt.Errorf("timeout_msは0以上で指定してください")
	}
	env := make(map[string]string, len(args.Env))
	for key, value := range args.Env {
		env[key] = fmt.Sprintf("%v", value)
	}
	if args.SandboxPermissions == "" {
		args.SandboxPermissions = args.Sandbox
	}
	if args.SandboxPermissions == "" {
		args.SandboxPermissions = string(domain.SandboxPermissionsUseDefault)
	}
	sandbox, err := domain.ParseSandboxPermissions(args.SandboxPermissions)
	if err != nil {
		return nil, err
	}
	if args.Justification == "" {
		args.Justification = args.Reason
	}
	input := &usecases.ExecuteCommandInput{
		Command:            args.Command,
		WorkDir:            args.Workdir,
		BaseDir:            args.BaseDir,
		TimeoutMs:          uint64(timeout),
		Env:                env,
		SandboxPermissions: sandbox,
		Justification:      args.Justification,
	}
	result, err := usecases.NewShellService().ExecuteCommand(input)
	if err != nil {
		return nil, err
	}
	payload, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("結果のシリアライズに失敗しました: %w", err)
	}
	return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: string(payload)}}}, nil
}

func handleListDenied(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	data, err := json.MarshalIndent(map[string][]string{"commands": usecases.NewShellService().ListDeniedCommands()}, "", "  ")
	if err != nil {
		return nil, err
	}
	return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: string(data)}}}, nil
}

func createServer() (*mcpInfraUsecases.Server, error) {
	s := mcpInfra.NewServer("Shell CLI Server", "1.0.0")
	tool := mcpInfra.NewTool(
		"execute",
		"Codex CLIのshellツール互換エクゼキュータ。command配列をそのままexecvpに渡して実行します。",
		mcpInfraUsecases.Property{
			Name:        "command",
			Type:        "array",
			Required:    true,
			Description: "execvpに渡すコマンドの配列",
			Items:       map[string]any{"type": "string"},
		},
		mcpInfraUsecases.Property{
			Name:        "workdir",
			Type:        "string",
			Description: "作業ディレクトリ。未指定時はbase_dirもしくはカレントディレクトリ",
		},
		mcpInfraUsecases.Property{
			Name:        "base_dir",
			Type:        "string",
			Description: "ベースディレクトリ。未指定時は環境変数SHELL_BASE_DIRECTORYまたはカレント",
		},
		mcpInfraUsecases.Property{
			Name:        "timeout_ms",
			Type:        "integer",
			Description: "ミリ秒単位のタイムアウト。0の場合は60秒",
		},
		mcpInfraUsecases.Property{
			Name:        "timeout",
			Type:        "integer",
			Description: "timeout_msのエイリアス",
		},
		mcpInfraUsecases.Property{
			Name:        "env",
			Type:        "object",
			Description: "KEY:VALUE形式の環境変数マップ",
		},
		mcpInfraUsecases.Property{
			Name:        "sandbox_permissions",
			Type:        "string",
			Description: "use_defaultまたはrequire_escalated",
		},
		mcpInfraUsecases.Property{
			Name:        "justification",
			Type:        "string",
			Description: "sandbox_permissions: require_escalated を設定した時の理由",
		},
	)
	if err := mcpInfra.AddTool(s, tool, handleShellExecute); err != nil {
		return nil, err
	}
	if err := mcpInfra.AddTool(s, mcpInfra.NewTool(
		"list_denied_commands",
		"defaultDeniedCommandsに登録されている危険コマンド一覧を返します",
	), handleListDenied); err != nil {
		return nil, err
	}
	mcpInfra.AddPrompt(s, &mcpInfraUsecases.Prompt{
		Name:        "shell_prompt",
		Description: "Guardrails for shell operations",
	}, func(context.Context, *mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for the shell executor.",
			Messages: []*mcpInfraUsecases.PromptMessage{{
				Role:    mcpInfraUsecases.RoleAssistant,
				Content: &mcpInfraUsecases.TextContent{Text: "Use shell_execute responsibly. Favor read-only commands unless escalation is justified."},
			}},
		}, nil
	})
	return s, nil
}

func BuildShellServer() {
	s, err := createServer()
	if err == nil {
		err = mcpInfra.Run(context.Background(), s)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
