package postgresql

import (
	"context"
	"encoding/json"
	"fmt"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
	usecases "github.com/landmaster135/devbox/internal/postgresql/usecases"
)

// PostgreSQLMCPHandler はMCPリクエストを処理するハンドラーです
type PostgreSQLMCPHandler struct {
	url      string
	timezone string
	service  *usecases.PostgreSQLService
}

// NewPostgreSQLMCPHandler は新しいPostgreSQLMCPHandlerを作成します
func NewPostgreSQLMCPHandler(databaseURL, timezone string) (*PostgreSQLMCPHandler, error) {
	service, err := usecases.NewPostgreSQLService(databaseURL, timezone)
	if err != nil {
		return nil, fmt.Errorf("PostgreSQLサービスの作成に失敗しました: %w", err)
	}

	return &PostgreSQLMCPHandler{
		url:      databaseURL,
		timezone: timezone,
		service:  service,
	}, nil
}

// Close はリソースを解放します
func (h *PostgreSQLMCPHandler) Close() error {
	return h.service.Close()
}

// HandleToQuery はSQL読み取り専用クエリを実行して、結果をJSON形式で返します
func (h *PostgreSQLMCPHandler) HandleToQuery(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	sqlQuery, err := requireString(request, "sql")
	if err != nil {
		return returnError(err)
	}

	result, err := h.service.HandleToQuery(ctx, sqlQuery)
	if err != nil {
		return returnError(err)
	}

	return returnJSONResult(result)
}

// HandleToGetTableSchema はテーブルのスキーマ情報を取得して、結果をテキスト形式で返します
func (h *PostgreSQLMCPHandler) HandleToGetTableSchema(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	tableName, err := requireString(request, "table_name")
	if err != nil {
		return returnError(err)
	}

	result, err := h.service.HandleToGetTableSchema(ctx, tableName)
	if err != nil {
		return returnError(err)
	}

	return returnTextResult(result)
}

// HandleToListTables はデータベース内のテーブル一覧を取得して、結果をテキスト形式で返します
func (h *PostgreSQLMCPHandler) HandleToListTables(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	result, err := h.service.HandleToListTables(ctx)
	if err != nil {
		return returnError(err)
	}

	return returnTextResult(result)
}

// HandleToGetTableSchemaMinimum はテーブルの最小限のスキーマ情報を取得して、結果をJSON形式で返します
func (h *PostgreSQLMCPHandler) HandleToGetTableSchemaMinimum(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	tableName, err := requireString(request, "table_name")
	if err != nil {
		return returnError(err)
	}

	result, err := h.service.HandleToGetTableSchemaMinimum(ctx, tableName)
	if err != nil {
		return returnError(err)
	}

	return returnTextResult(result)
}

// HandleToListTablesMinimum はデータベース内のテーブル一覧を取得して、結果をJSON形式で返します
func (h *PostgreSQLMCPHandler) HandleToListTablesMinimum(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	result, err := h.service.HandleToListTablesMinimum(ctx)
	if err != nil {
		return returnError(err)
	}

	return returnTextResult(result)
}

// HandleToDumpTable はテーブルの全レコードをダンプして、結果をJSON形式で返します
func (h *PostgreSQLMCPHandler) HandleToDumpTable(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	tableName, err := requireString(request, "table_name")
	if err != nil {
		return nil, err
	}

	outputPath := getString(request, "output_path", "")
	format := getString(request, "format", "json")

	var limit *int
	if limitValue := getInt(request, "limit", 0); limitValue > 0 {
		limit = &limitValue
	}

	result, err := usecases.HandleToDumpTable(ctx, h.url, h.timezone, tableName, outputPath, format, limit)
	if err != nil {
		return nil, fmt.Errorf("テーブルダンプの実行に失敗しました: %v", err)
	}

	return returnJSONResult(result)
}

// #==============================================================#
// ##          Helper Functions                                  ##
// #==============================================================#

// returnJSONResult は結果をJSON形式で返却します
func returnJSONResult(result interface{}) (*mcpInfraUsecases.CallToolResult, error) {
	jsonResult, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return nil, err
	}
	return returnTextResult(string(jsonResult))
}

// returnTextResult はテキスト結果を返却します
func returnTextResult(result string) (*mcpInfraUsecases.CallToolResult, error) {
	return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: result}}}, nil
}

// returnError はエラーを返却します
func returnError(err error) (*mcpInfraUsecases.CallToolResult, error) {
	return nil, fmt.Errorf("database error: %w", err)
}

func requireString(request *mcpInfraUsecases.CallToolRequest, key string) (string, error) {
	var args map[string]json.RawMessage
	if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
		return "", err
	}
	raw, ok := args[key]
	if !ok {
		return "", fmt.Errorf("missing required argument %s", key)
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", err
	}
	return value, nil
}
func getString(request *mcpInfraUsecases.CallToolRequest, key, fallback string) string {
	var args map[string]json.RawMessage
	if json.Unmarshal(request.Params.Arguments, &args) != nil {
		return fallback
	}
	var value string
	if json.Unmarshal(args[key], &value) != nil {
		return fallback
	}
	return value
}
func getInt(request *mcpInfraUsecases.CallToolRequest, key string, fallback int) int {
	var args map[string]json.RawMessage
	if json.Unmarshal(request.Params.Arguments, &args) != nil {
		return fallback
	}
	var value int
	if json.Unmarshal(args[key], &value) != nil {
		return fallback
	}
	return value
}
