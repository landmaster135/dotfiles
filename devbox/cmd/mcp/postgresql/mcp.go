package postgresql

import (
	"context"
	"fmt"
	"os"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Mark3labs()

const (
	version = "1.0.0"
)

// setPostgreSQLQueryServer は受け取ったMCPサーバにPostgreSQL用のツールを付与して、そのMCPサーバを返します。
func setPostgreSQLQueryServer(databaseURL, timezone string, s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	// PostgreSQLハンドラーを初期化
	handler, err := NewPostgreSQLMCPHandler(databaseURL, timezone)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create PostgreSQL handler: %v\n", err)
		os.Exit(1)
	}

	// ツール1: SQL読み取り専用クエリの実行
	queryTool := mcpInfra.NewTool("query",
		mcpInfra.WithDescription("Run a read-only SQL query"),
		mcpInfra.WithString("sql",
			mcpInfra.Required(),
			mcpInfra.Description("SQL query to execute"),
		),
	)
	mcpInfra.AddTool(s, queryTool, handler.HandleToQuery)

	// ツール2: テーブルスキーマの取得
	getTableSchemaTool := mcpInfra.NewTool("get_table_schema",
		mcpInfra.WithDescription("Get schema information for a database table"),
		mcpInfra.WithString("table_name",
			mcpInfra.Required(),
			mcpInfra.Description("Name of the table"),
		),
	)
	mcpInfra.AddTool(s, getTableSchemaTool, handler.HandleToGetTableSchema)

	// ツール3: テーブル一覧の取得（最小限の情報）
	listTablesMinimumTool := mcpInfra.NewTool("list_tables_minimum",
		mcpInfra.WithDescription("List all tables in the database"),
	)
	mcpInfra.AddTool(s, listTablesMinimumTool, handler.HandleToListTablesMinimum)

	// ツール4: テーブルの最小限のスキーマ情報を取得
	getTableSchemaMinimumTool := mcpInfra.NewTool("get_table_schema_minimum",
		mcpInfra.WithDescription("Get minimal schema information for a database table (column names and data types only)"),
		mcpInfra.WithString("table_name",
			mcpInfra.Required(),
			mcpInfra.Description("Name of the table"),
		),
	)
	mcpInfra.AddTool(s, getTableSchemaMinimumTool, handler.HandleToGetTableSchemaMinimum)

	// ツール5: テーブル一覧の取得
	listTablesTool := mcpInfra.NewTool("list_tables",
		mcpInfra.WithDescription("List all tables in the database"),
	)
	mcpInfra.AddTool(s, listTablesTool, handler.HandleToListTables)

	// ツール6: テーブルダンプ
	dumpTableTool := mcpInfra.NewTool("dump_table",
		mcpInfra.WithDescription("Dump all records from a specified table to a file"),
		mcpInfra.WithString("table_name",
			mcpInfra.Required(),
			mcpInfra.Description("Name of the table to dump"),
		),
		mcpInfra.WithString("output_path",
			mcpInfra.Description("Absolute directory path to save the dump file (default: current directory)"),
		),
		mcpInfra.WithString("format",
			mcpInfra.Description("Output format: json, csv, or sql (default: json)"),
		),
		mcpInfra.WithNumber("limit",
			mcpInfra.Description("Maximum number of records to dump (optional)"),
		),
	)
	mcpInfra.AddTool(s, dumpTableTool, handler.HandleToDumpTable)

	return s
}

func addPromptIntoServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	prompt := mcpInfra.NewPrompt("system_prompt_01",
		mcpInfra.WithPromptDescription("This is a prompt for the PostgreSQL client."),
	)
	mcpInfra.AddPrompt(s, prompt, func(ctx context.Context, request mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for the PostgreSQL client.",
			Messages: []mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: mcpInfra.NewTextContent("You use this great client for PostgreSQL well."),
				},
			},
		}, nil
	})
	return s
}

func createPostgreSQLServer() *mcpInfraUsecases.MCPServer {
	// 環境変数からデータベースURLを取得
	databaseURL := os.Getenv("POSTGRESQL_DATABASE_URL")
	if databaseURL == "" {
		fmt.Fprintln(os.Stderr, "Error: POSTGRESQL_DATABASE_URL environment variable not set.")
		os.Exit(1)
	}
	timezone := os.Getenv("POSTGRESQL_TIMEZONE")

	// MCPサーバーを作成
	s := mcpInfra.NewMCPServer(
		"PostgreSQL Database Server",
		version,
		mcpInfra.WithResourceCapabilities(true, true),
		mcpInfra.WithPromptCapabilities(true),
		mcpInfra.WithLogging(),
	)
	s = setPostgreSQLQueryServer(databaseURL, timezone, s)

	// プロンプト
	s = addPromptIntoServer(s)

	return s
}

// BuildPostgreSQLServer はPostgreSQLのMCPサーバーを構築します
func BuildPostgreSQLServer() {
	s := createPostgreSQLServer()

	// サーバーを起動
	if err := mcpInfra.ServeStdio(s); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
	}
}
