package postgresql

import (
	"context"
	"fmt"
	"os"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Official()

func setPostgreSQLQueryServer(s *mcpInfraUsecases.Server, handler *PostgreSQLMCPHandler) error {
	tools := []struct {
		tool    *mcpInfraUsecases.Tool
		handler mcpInfraUsecases.ToolHandler
	}{
		{
			mcpInfra.NewTool(
				"query",
				"Run a read-only SQL query",
				mcpInfraUsecases.Property{
					Name:        "sql",
					Type:        "string",
					Required:    true,
					Description: "SQL query to execute",
				},
			),
			handler.HandleToQuery,
		},
		{
			mcpInfra.NewTool(
				"get_table_schema",
				"Get schema information for a database table",
				mcpInfraUsecases.Property{
					Name:        "table_name",
					Type:        "string",
					Required:    true,
					Description: "Name of the table",
				},
			),
			handler.HandleToGetTableSchema,
		},
		{mcpInfra.NewTool(
			"list_tables_minimum",
			"List all tables in the database",
		), handler.HandleToListTablesMinimum},
		{
			mcpInfra.NewTool(
				"get_table_schema_minimum",
				"Get minimal schema information for a database table (column names and data types only)",
				mcpInfraUsecases.Property{
					Name:        "table_name",
					Type:        "string",
					Required:    true,
					Description: "Name of the table",
				},
			),
			handler.HandleToGetTableSchemaMinimum,
		},
		{mcpInfra.NewTool(
			"list_tables",
			"List all tables in the database",
		), handler.HandleToListTables},
		{mcpInfra.NewTool(
			"dump_table",
			"Dump all records from a specified table to a file",
			mcpInfraUsecases.Property{
				Name:        "table_name",
				Type:        "string",
				Required:    true,
				Description: "Name of the table to dump",
			},
			mcpInfraUsecases.Property{
				Name:        "output_path",
				Type:        "string",
				Description: "Absolute directory path to save the dump file (default: current directory)",
			},
			mcpInfraUsecases.Property{
				Name:        "format",
				Type:        "string",
				Description: "Output format: json, csv, or sql (default: json)",
			},
			mcpInfraUsecases.Property{
				Name:        "limit",
				Type:        "integer",
				Description: "Maximum number of records to dump (optional)",
			},
		), handler.HandleToDumpTable},
	}
	for _, entry := range tools {
		if err := mcpInfra.AddTool(s, entry.tool, entry.handler); err != nil {
			return err
		}
	}
	return nil
}

func createPostgreSQLServer(handler *PostgreSQLMCPHandler) (*mcpInfraUsecases.Server, error) {
	s := mcpInfra.NewServer("PostgreSQL Database Server", "1.0.0")
	if err := setPostgreSQLQueryServer(s, handler); err != nil {
		return nil, err
	}
	mcpInfra.AddPrompt(s, &mcpInfraUsecases.Prompt{
		Name:        "system_prompt_01",
		Description: "This is a prompt for the PostgreSQL client.",
	}, func(context.Context, *mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for the PostgreSQL client.",
			Messages: []*mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: &mcpInfraUsecases.TextContent{Text: "You use this great client for PostgreSQL well."},
				},
			},
		}, nil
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
