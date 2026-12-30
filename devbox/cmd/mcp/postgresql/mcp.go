package postgresql

import (
	"context"
	"fmt"
	"os"

	"github.com/landmaster135/devbox/internal/mcp_infra_official/infrastructures/official"
	mcpinfra "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var mcpInfra = mcpinfra.NewService(nil).Official()

func setPostgreSQLQueryServer(s *mcp.Server, handler *PostgreSQLMCPHandler) error {
	tools := []struct {
		tool    *mcp.Tool
		handler mcp.ToolHandler
	}{
		{official.NewTool("query", "Run a read-only SQL query", official.Property{Name: "sql", Type: "string", Required: true, Description: "SQL query to execute"}), handler.HandleToQuery},
		{official.NewTool("get_table_schema", "Get schema information for a database table", official.Property{Name: "table_name", Type: "string", Required: true, Description: "Name of the table"}), handler.HandleToGetTableSchema},
		{official.NewTool("list_tables_minimum", "List all tables in the database"), handler.HandleToListTablesMinimum},
		{official.NewTool("get_table_schema_minimum", "Get minimal schema information for a database table (column names and data types only)", official.Property{Name: "table_name", Type: "string", Required: true, Description: "Name of the table"}), handler.HandleToGetTableSchemaMinimum},
		{official.NewTool("list_tables", "List all tables in the database"), handler.HandleToListTables},
		{official.NewTool("dump_table", "Dump all records from a specified table to a file", official.Property{Name: "table_name", Type: "string", Required: true, Description: "Name of the table to dump"}, official.Property{Name: "output_path", Type: "string", Description: "Absolute directory path to save the dump file (default: current directory)"}, official.Property{Name: "format", Type: "string", Description: "Output format: json, csv, or sql (default: json)"}, official.Property{Name: "limit", Type: "integer", Description: "Maximum number of records to dump (optional)"}), handler.HandleToDumpTable},
	}
	for _, entry := range tools {
		if err := mcpInfra.AddTool(s, entry.tool, entry.handler); err != nil {
			return err
		}
	}
	return nil
}

func createPostgreSQLServer(handler *PostgreSQLMCPHandler) (*mcp.Server, error) {
	s := mcpInfra.NewServer("PostgreSQL Database Server", "1.0.0")
	if err := setPostgreSQLQueryServer(s, handler); err != nil {
		return nil, err
	}
	mcpInfra.AddPrompt(s, &mcp.Prompt{Name: "system_prompt_01", Description: "This is a prompt for the PostgreSQL client."}, func(context.Context, *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		return &mcp.GetPromptResult{Description: "System prompt for the PostgreSQL client.", Messages: []*mcp.PromptMessage{{Role: mcpinfra.RoleAssistant, Content: &mcp.TextContent{Text: "You use this great client for PostgreSQL well."}}}}, nil
	})
	return s, nil
}

func BuildPostgreSQLServer() {
	url := os.Getenv("POSTGRESQL_DATABASE_URL")
	if url == "" {
		fmt.Fprintln(os.Stderr, "Error: POSTGRESQL_DATABASE_URL environment variable not set.")
		os.Exit(1)
	}
	handler, err := NewPostgreSQLMCPHandler(url, os.Getenv("POSTGRESQL_TIMEZONE"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create PostgreSQL handler: %v\n", err)
		os.Exit(1)
	}
	defer handler.Close()
	s, err := createPostgreSQLServer(handler)
	if err == nil {
		err = mcpInfra.Run(context.Background(), s)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
