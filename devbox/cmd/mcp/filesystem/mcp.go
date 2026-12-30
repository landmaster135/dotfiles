package filesystem

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	usecases "github.com/landmaster135/devbox/internal/filesystem/usecases"

	"github.com/landmaster135/devbox/internal/mcp_infra_official/infrastructures/official"
	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Official()

// #==============================================================#
// ##          Handlers                                          ##
// #==============================================================#
func handleReadFile(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	path, err := requiredString(request, "path")
	if err != nil {
		return nil, err
	}

	// サービスの初期化
	fsService := usecases.NewFileSystemService([]string{path})
	offset := getInt(request, "offset", 1)
	limit := getInt(request, "limit", 2000)
	content, err := fsService.ReadFile(path, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("ファイルの読み取りに失敗しました: %v", err)
	}

	return textResult(content), nil
}

func handleWriteFile(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	path, err := requiredString(request, "path")
	if err != nil {
		return nil, err
	}

	content, err := requiredString(request, "content")
	if err != nil {
		return nil, err
	}

	// サービスの初期化
	fsService := usecases.NewFileSystemService([]string{path})
	err = fsService.WriteFile(path, content)
	if err != nil {
		return nil, fmt.Errorf("ファイルの書き込みに失敗しました: %v", err)
	}

	return textResult(fmt.Sprintf("ファイル %s への書き込みに成功しました", path)), nil
}

func handleCreateDirectory(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	path, err := requiredString(request, "path")
	if err != nil {
		return nil, err
	}

	// サービスの初期化
	fsService := usecases.NewFileSystemService([]string{path})
	err = fsService.CreateDirectory(path)
	if err != nil {
		return nil, fmt.Errorf("ディレクトリの作成に失敗しました: %v", err)
	}

	return textResult(fmt.Sprintf("ディレクトリ %s の作成に成功しました", path)), nil
}

func handleListDirectory(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	path, err := requiredString(request, "path")
	if err != nil {
		return nil, err
	}
	offset := getInt(request, "offset", 1)
	limit := getInt(request, "limit", 25)
	if offset <= 0 {
		return nil, fmt.Errorf("offsetは1以上で指定してください")
	}
	if limit <= 0 {
		return nil, fmt.Errorf("limitは1以上で指定してください")
	}

	// サービスの初期化
	fsService := usecases.NewFileSystemService([]string{path})
	entries, err := fsService.ListDirectoryWithOptions(path, usecases.ListDirectoryOptions{
		Offset: offset,
		Limit:  limit,
	})
	if err != nil {
		return nil, fmt.Errorf("ディレクトリの一覧取得に失敗しました: %v", err)
	}

	return textResult(strings.Join(entries, "\n")), nil
}

func handleDirectoryTree(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	path, err := requiredString(request, "path")
	if err != nil {
		return nil, err
	}
	offset := getInt(request, "offset", 1)
	limit := getInt(request, "limit", 25)
	depth := getInt(request, "depth", 0)
	if offset <= 0 {
		return nil, fmt.Errorf("offsetは1以上で指定してください")
	}
	if limit <= 0 {
		return nil, fmt.Errorf("limitは1以上で指定してください")
	}
	if depth < 0 {
		return nil, fmt.Errorf("depthは0以上で指定してください")
	}

	// サービスの初期化
	fsService := usecases.NewFileSystemService([]string{path})
	yamlStr, err := fsService.GetDirectoryTreeAsYAMLWithOptions(path, usecases.DirectoryTreeOptions{
		Offset: offset,
		Limit:  limit,
		Depth:  depth,
	})
	if err != nil {
		return nil, fmt.Errorf("ディレクトリツリーの取得に失敗しました: %v", err)
	}

	return textResult(yamlStr), nil
}

func handleMoveFile(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	source, err := requiredString(request, "source")
	if err != nil {
		return nil, err
	}

	destination, err := requiredString(request, "destination")
	if err != nil {
		return nil, err
	}

	// サービスの初期化（両方のパスを許可）
	fsService := usecases.NewFileSystemService([]string{source, destination})
	err = fsService.MoveFile(source, destination)
	if err != nil {
		return nil, fmt.Errorf("ファイルの移動に失敗しました: %v", err)
	}

	return textResult(fmt.Sprintf("%s から %s への移動に成功しました", source, destination)), nil
}

func handleGrepFiles(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	path, err := requiredString(request, "path")
	if err != nil {
		return nil, err
	}

	pattern, err := requiredString(request, "pattern")
	if err != nil {
		return nil, err
	}

	// サービスの初期化
	fsService := usecases.NewFileSystemService([]string{path})
	results, err := fsService.SearchFiles(path, pattern)
	if err != nil {
		return nil, fmt.Errorf("ファイルの検索に失敗しました: %v", err)
	}

	if len(results) == 0 {
		return textResult("一致するものが見つかりませんでした"), nil
	}

	return textResult(strings.Join(results, "\n")), nil
}

func handleGetFileInfo(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	path, err := requiredString(request, "path")
	if err != nil {
		return nil, err
	}

	// サービスの初期化
	fsService := usecases.NewFileSystemService([]string{path})
	result, err := fsService.GetFileInfoAsText(path)
	if err != nil {
		return nil, fmt.Errorf("ファイル情報の取得に失敗しました: %v", err)
	}

	return textResult(result), nil
}

func handleListAllowedDirectories(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	path, err := requiredString(request, "path")
	if err != nil {
		return nil, err
	}

	// サービスの初期化
	fsService := usecases.NewFileSystemService([]string{path})
	result := fsService.GetAllowedDirectoriesAsText()

	return textResult(result), nil
}

func requiredString(request *mcp.CallToolRequest, key string) (string, error) {
	var args map[string]json.RawMessage
	if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
		return "", err
	}
	raw, ok := args[key]
	if !ok {
		return "", fmt.Errorf("required argument %q not found", key)
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", err
	}
	return value, nil
}
func getInt(request *mcp.CallToolRequest, key string, fallback int) int {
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
func textResult(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}
}
func addPromptIntoServer(s *mcp.Server) *mcp.Server {
	mcpInfra.AddPrompt(s, &mcp.Prompt{Name: "system_prompt_01", Description: "This is a prompt for the filesystem."}, func(context.Context, *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		return &mcp.GetPromptResult{Description: "System prompt for the filesystem.", Messages: []*mcp.PromptMessage{{Role: mcpInfraUsecases.RoleAssistant, Content: &mcp.TextContent{Text: "You use this great filesystem well."}}}}, nil
	})
	return s
}
func createServer() (*mcp.Server, error) {
	s := mcpInfra.NewServer("Secure Filesystem Server", "1.0.0")
	tools := []struct {
		tool    *mcp.Tool
		handler mcp.ToolHandler
	}{
		{official.NewTool("read_file", "ファイルシステムからファイルの内容を読み取ります。様々なテキストエンコーディングを処理し、ファイルが読み取れない場合は詳細なエラーメッセージを提供します。単一のファイルの内容を調べる必要がある場合に使用します。許可されたディレクトリ内でのみ動作します。", official.Property{Name: "path", Type: "string", Required: true, Description: "読み取るファイルのパス"}, official.Property{Name: "offset", Type: "integer", Required: false, Description: "開始行番号。省略時は1"}, official.Property{Name: "limit", Type: "integer", Required: false, Description: "始まりから返す最大行数。省略時は2000"}), handleReadFile},
		{official.NewTool("write_file", "新しいファイルを作成するか、既存のファイルを新しい内容で完全に上書きします。警告なしに既存のファイルを上書きするため、注意して使用してください。適切なエンコーディングでテキスト内容を処理します。許可されたディレクトリ内でのみ動作します。", official.Property{Name: "path", Type: "string", Required: true, Description: "書き込むファイルのパス"}, official.Property{Name: "content", Type: "string", Required: true, Description: "ファイルに書き込む内容"}), handleWriteFile},
		{official.NewTool("create_directory", "新しいディレクトリを作成するか、ディレクトリが存在することを確認します。1回の操作で複数のネストされたディレクトリを作成できます。ディレクトリが既に存在する場合、この操作は静かに成功します。プロジェクトのディレクトリ構造を設定したり、必要なパスが存在することを確認したりするのに最適です。許可されたディレクトリ内でのみ動作します。", official.Property{Name: "path", Type: "string", Required: true, Description: "作成するディレクトリのパス"}), handleCreateDirectory},
		{official.NewTool("list_directory", "指定されたパス内のすべてのファイルとディレクトリの詳細な一覧を取得します。結果は[FILE]と[DIR]のプレフィックスでファイルとディレクトリを明確に区別します。このツールはディレクトリ構造を理解し、ディレクトリ内の特定のファイルを見つけるのに不可欠です。許可されたディレクトリ内でのみ動作します。", official.Property{Name: "path", Type: "string", Required: true, Description: "一覧表示するディレクトリのパス"}, official.Property{Name: "offset", Type: "integer", Required: false, Description: "結果の開始ディレクトリの位置。省略時は1"}, official.Property{Name: "limit", Type: "integer", Required: false, Description: "返す最大件数。省略時は25"}), handleListDirectory},
		{official.NewTool("directory_tree", "ファイルとディレクトリの再帰的なツリービューをJSON構造として取得します。各エントリには「name」、「type」（file/directory）、ディレクトリの場合は「children」が含まれます。ファイルには子配列がなく、ディレクトリには常に子配列（空の場合もあります）があります。出力は読みやすさのために2スペースのインデントでフォーマットされています。許可されたディレクトリ内でのみ動作します。", official.Property{Name: "path", Type: "string", Required: true, Description: "ツリーを取得するディレクトリのパス"}, official.Property{Name: "offset", Type: "integer", Required: false, Description: "開始するディレクトリの位置。省略時は1"}, official.Property{Name: "limit", Type: "integer", Required: false, Description: "返す最大件数。省略時は25"}, official.Property{Name: "depth", Type: "integer", Required: false, Description: "辿る最大深さ。0は無制限"}), handleDirectoryTree},
		{official.NewTool("move_file", "ファイルとディレクトリを移動または名前変更します。ディレクトリ間でファイルを移動し、1回の操作でそれらの名前を変更できます。宛先が存在する場合、操作は失敗します。異なるディレクトリ間で動作し、同じディレクトリ内での単純な名前変更にも使用できます。ソースと宛先の両方が許可されたディレクトリ内にある必要があります。", official.Property{Name: "source", Type: "string", Required: true, Description: "移動するファイルまたはディレクトリのパス"}, official.Property{Name: "destination", Type: "string", Required: true, Description: "移動先のパス"}), handleMoveFile},
		{official.NewTool("grep_files", "指定した正規表現に一致するファイルとディレクトリ名を再帰的に検索します。開始パスからサブディレクトリを辿り、一致したエントリの絶対パスを返します。許可されたディレクトリ内でのみ検索します。", official.Property{Name: "path", Type: "string", Required: true, Description: "検索を開始するディレクトリのパス"}, official.Property{Name: "pattern", Type: "string", Required: true, Description: "Go互換の正規表現"}), handleGrepFiles},
		{official.NewTool("get_file_info", "ファイルまたはディレクトリに関する詳細なメタデータを取得します。サイズ、作成時間、最終変更時間、権限、タイプなどの包括的な情報を返します。このツールは、実際の内容を読み取らずにファイルの特性を理解するのに最適です。許可されたディレクトリ内でのみ動作します。", official.Property{Name: "path", Type: "string", Required: true, Description: "情報を取得するファイルまたはディレクトリのパス"}), handleGetFileInfo},
		{official.NewTool("list_allowed_directories", "このサーバーがアクセスできるディレクトリのリストを返します。ファイルにアクセスする前に、どのディレクトリが利用可能かを理解するために使用します。", official.Property{Name: "path", Type: "string", Required: true, Description: "確認するパス"}), handleListAllowedDirectories},
	}
	for _, entry := range tools {
		if err := mcpInfra.AddTool(s, entry.tool, entry.handler); err != nil {
			return nil, err
		}
	}
	return addPromptIntoServer(s), nil
}
func BuildFileSystemServer() {
	s, err := createServer()
	if err == nil {
		err = mcpInfra.Run(context.Background(), s)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "サーバーエラー: %v\n", err)
		os.Exit(1)
	}
}
