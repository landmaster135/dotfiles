package filesystem

import (
	"context"
	"fmt"
	"strings"

	usecases "github.com/landmaster135/devbox/internal/filesystem/usecases"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Mark3labs()

// #==============================================================#
// ##          Handlers                                          ##
// #==============================================================#
func handleReadFile(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	path, err := request.RequireString("path")
	if err != nil {
		return nil, err
	}

	// サービスの初期化
	fsService := usecases.NewFileSystemService([]string{path})
	offset := request.GetInt("offset", 1)
	limit := request.GetInt("limit", 2000)
	content, err := fsService.ReadFile(path, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("ファイルの読み取りに失敗しました: %v", err)
	}

	return mcpInfra.NewToolResultText(content), nil
}

func handleWriteFile(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	path, err := request.RequireString("path")
	if err != nil {
		return nil, err
	}

	content, err := request.RequireString("content")
	if err != nil {
		return nil, err
	}

	// サービスの初期化
	fsService := usecases.NewFileSystemService([]string{path})
	err = fsService.WriteFile(path, content)
	if err != nil {
		return nil, fmt.Errorf("ファイルの書き込みに失敗しました: %v", err)
	}

	return mcpInfra.NewToolResultText(fmt.Sprintf("ファイル %s への書き込みに成功しました", path)), nil
}

func handleCreateDirectory(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	path, err := request.RequireString("path")
	if err != nil {
		return nil, err
	}

	// サービスの初期化
	fsService := usecases.NewFileSystemService([]string{path})
	err = fsService.CreateDirectory(path)
	if err != nil {
		return nil, fmt.Errorf("ディレクトリの作成に失敗しました: %v", err)
	}

	return mcpInfra.NewToolResultText(fmt.Sprintf("ディレクトリ %s の作成に成功しました", path)), nil
}

func handleListDirectory(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	path, err := request.RequireString("path")
	if err != nil {
		return nil, err
	}
	offset := request.GetInt("offset", 1)
	limit := request.GetInt("limit", 25)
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

	return mcpInfra.NewToolResultText(strings.Join(entries, "\n")), nil
}

func handleDirectoryTree(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	path, err := request.RequireString("path")
	if err != nil {
		return nil, err
	}
	offset := request.GetInt("offset", 1)
	limit := request.GetInt("limit", 25)
	depth := request.GetInt("depth", 0)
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

	return mcpInfra.NewToolResultText(yamlStr), nil
}

func handleMoveFile(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	source, err := request.RequireString("source")
	if err != nil {
		return nil, err
	}

	destination, err := request.RequireString("destination")
	if err != nil {
		return nil, err
	}

	// サービスの初期化（両方のパスを許可）
	fsService := usecases.NewFileSystemService([]string{source, destination})
	err = fsService.MoveFile(source, destination)
	if err != nil {
		return nil, fmt.Errorf("ファイルの移動に失敗しました: %v", err)
	}

	return mcpInfra.NewToolResultText(fmt.Sprintf("%s から %s への移動に成功しました", source, destination)), nil
}

func handleGrepFiles(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	path, err := request.RequireString("path")
	if err != nil {
		return nil, err
	}

	pattern, err := request.RequireString("pattern")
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
		return mcpInfra.NewToolResultText("一致するものが見つかりませんでした"), nil
	}

	return mcpInfra.NewToolResultText(strings.Join(results, "\n")), nil
}

func handleGetFileInfo(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	path, err := request.RequireString("path")
	if err != nil {
		return nil, err
	}

	// サービスの初期化
	fsService := usecases.NewFileSystemService([]string{path})
	result, err := fsService.GetFileInfoAsText(path)
	if err != nil {
		return nil, fmt.Errorf("ファイル情報の取得に失敗しました: %v", err)
	}

	return mcpInfra.NewToolResultText(result), nil
}

func handleListAllowedDirectories(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	path, err := request.RequireString("path")
	if err != nil {
		return nil, err
	}

	// サービスの初期化
	fsService := usecases.NewFileSystemService([]string{path})
	result := fsService.GetAllowedDirectoriesAsText()

	return mcpInfra.NewToolResultText(result), nil
}

func addPromptIntoServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	prompt := mcpInfra.NewPrompt("system_prompt_01",
		mcpInfra.WithPromptDescription("This is a prompt for the filesystem."),
	)
	mcpInfra.AddPrompt(s, prompt, func(ctx context.Context, request mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for the filesystem.",
			Messages: []mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: mcpInfra.NewTextContent("You use this great filesystem well."),
				},
			},
		}, nil
	})
	return s
}

// BuildFileSystemServer はファイルシステムMCPサーバーを構築する関数です
func BuildFileSystemServer() {
	// サーバーの設定
	s := mcpInfra.NewMCPServer(
		"Secure Filesystem Server",
		"1.0.0",
		mcpInfra.WithResourceCapabilities(true, true),
		mcpInfra.WithPromptCapabilities(true),
		mcpInfra.WithLogging(),
	)

	// ファイル読み取りツール
	readFileTool := mcpInfra.NewTool("read_file",
		mcpInfra.WithDescription("ファイルシステムからファイルの内容を読み取ります。様々なテキストエンコーディングを処理し、ファイルが読み取れない場合は詳細なエラーメッセージを提供します。単一のファイルの内容を調べる必要がある場合に使用します。許可されたディレクトリ内でのみ動作します。"),
		mcpInfra.WithString("path",
			mcpInfra.Required(),
			mcpInfra.Description("読み取るファイルのパス"),
		),
		mcpInfra.WithNumber("offset",
			mcpInfra.Description("開始行番号。省略時は1"),
		),
		mcpInfra.WithNumber("limit",
			mcpInfra.Description("始まりから返す最大行数。省略時は2000"),
		),
	)

	mcpInfra.AddTool(s, readFileTool, handleReadFile)

	// ファイル書き込みツール
	writeFileTool := mcpInfra.NewTool("write_file",
		mcpInfra.WithDescription("新しいファイルを作成するか、既存のファイルを新しい内容で完全に上書きします。警告なしに既存のファイルを上書きするため、注意して使用してください。適切なエンコーディングでテキスト内容を処理します。許可されたディレクトリ内でのみ動作します。"),
		mcpInfra.WithString("path",
			mcpInfra.Required(),
			mcpInfra.Description("書き込むファイルのパス"),
		),
		mcpInfra.WithString("content",
			mcpInfra.Required(),
			mcpInfra.Description("ファイルに書き込む内容"),
		),
	)

	mcpInfra.AddTool(s, writeFileTool, handleWriteFile)

	// ディレクトリ作成ツール
	createDirTool := mcpInfra.NewTool("create_directory",
		mcpInfra.WithDescription("新しいディレクトリを作成するか、ディレクトリが存在することを確認します。1回の操作で複数のネストされたディレクトリを作成できます。ディレクトリが既に存在する場合、この操作は静かに成功します。プロジェクトのディレクトリ構造を設定したり、必要なパスが存在することを確認したりするのに最適です。許可されたディレクトリ内でのみ動作します。"),
		mcpInfra.WithString("path",
			mcpInfra.Required(),
			mcpInfra.Description("作成するディレクトリのパス"),
		),
	)

	mcpInfra.AddTool(s, createDirTool, handleCreateDirectory)

	// ディレクトリ一覧ツール
	listDirTool := mcpInfra.NewTool("list_directory",
		mcpInfra.WithDescription("指定されたパス内のすべてのファイルとディレクトリの詳細な一覧を取得します。結果は[FILE]と[DIR]のプレフィックスでファイルとディレクトリを明確に区別します。このツールはディレクトリ構造を理解し、ディレクトリ内の特定のファイルを見つけるのに不可欠です。許可されたディレクトリ内でのみ動作します。"),
		mcpInfra.WithString("path",
			mcpInfra.Required(),
			mcpInfra.Description("一覧表示するディレクトリのパス"),
		),
		mcpInfra.WithNumber("offset",
			mcpInfra.Description("結果の開始ディレクトリの位置。省略時は1"),
		),
		mcpInfra.WithNumber("limit",
			mcpInfra.Description("返す最大件数。省略時は25"),
		),
	)

	mcpInfra.AddTool(s, listDirTool, handleListDirectory)

	// ディレクトリツリーツール
	dirTreeTool := mcpInfra.NewTool("directory_tree",
		mcpInfra.WithDescription("ファイルとディレクトリの再帰的なツリービューをJSON構造として取得します。各エントリには「name」、「type」（file/directory）、ディレクトリの場合は「children」が含まれます。ファイルには子配列がなく、ディレクトリには常に子配列（空の場合もあります）があります。出力は読みやすさのために2スペースのインデントでフォーマットされています。許可されたディレクトリ内でのみ動作します。"),
		mcpInfra.WithString("path",
			mcpInfra.Required(),
			mcpInfra.Description("ツリーを取得するディレクトリのパス"),
		),
		mcpInfra.WithNumber("offset",
			mcpInfra.Description("開始するディレクトリの位置。省略時は1"),
		),
		mcpInfra.WithNumber("limit",
			mcpInfra.Description("返す最大件数。省略時は25"),
		),
		mcpInfra.WithNumber("depth",
			mcpInfra.Description("辿る最大深さ。0は無制限"),
		),
	)

	mcpInfra.AddTool(s, dirTreeTool, handleDirectoryTree)

	// ファイル移動ツール
	moveFileTool := mcpInfra.NewTool("move_file",
		mcpInfra.WithDescription("ファイルとディレクトリを移動または名前変更します。ディレクトリ間でファイルを移動し、1回の操作でそれらの名前を変更できます。宛先が存在する場合、操作は失敗します。異なるディレクトリ間で動作し、同じディレクトリ内での単純な名前変更にも使用できます。ソースと宛先の両方が許可されたディレクトリ内にある必要があります。"),
		mcpInfra.WithString("source",
			mcpInfra.Required(),
			mcpInfra.Description("移動するファイルまたはディレクトリのパス"),
		),
		mcpInfra.WithString("destination",
			mcpInfra.Required(),
			mcpInfra.Description("移動先のパス"),
		),
	)

	mcpInfra.AddTool(s, moveFileTool, handleMoveFile)

	// ファイル検索ツール
	grepFilesTool := mcpInfra.NewTool("grep_files",
		mcpInfra.WithDescription("指定した正規表現に一致するファイルとディレクトリ名を再帰的に検索します。開始パスからサブディレクトリを辿り、一致したエントリの絶対パスを返します。許可されたディレクトリ内でのみ検索します。"),
		mcpInfra.WithString("path",
			mcpInfra.Required(),
			mcpInfra.Description("検索を開始するディレクトリのパス"),
		),
		mcpInfra.WithString("pattern",
			mcpInfra.Required(),
			mcpInfra.Description("Go互換の正規表現"),
		),
	)

	mcpInfra.AddTool(s, grepFilesTool, handleGrepFiles)

	// ファイル情報取得ツール
	fileInfoTool := mcpInfra.NewTool("get_file_info",
		mcpInfra.WithDescription("ファイルまたはディレクトリに関する詳細なメタデータを取得します。サイズ、作成時間、最終変更時間、権限、タイプなどの包括的な情報を返します。このツールは、実際の内容を読み取らずにファイルの特性を理解するのに最適です。許可されたディレクトリ内でのみ動作します。"),
		mcpInfra.WithString("path",
			mcpInfra.Required(),
			mcpInfra.Description("情報を取得するファイルまたはディレクトリのパス"),
		),
	)

	mcpInfra.AddTool(s, fileInfoTool, handleGetFileInfo)

	// 許可されたディレクトリ一覧ツール
	allowedDirsTool := mcpInfra.NewTool("list_allowed_directories",
		mcpInfra.WithDescription("このサーバーがアクセスできるディレクトリのリストを返します。ファイルにアクセスする前に、どのディレクトリが利用可能かを理解するために使用します。"),
		mcpInfra.WithString("path",
			mcpInfra.Required(),
			mcpInfra.Description("確認するパス"),
		),
	)

	mcpInfra.AddTool(s, allowedDirsTool, handleListAllowedDirectories)

	// プロンプト
	s = addPromptIntoServer(s)

	// サーバーの起動
	if err := mcpInfra.ServeStdio(s); err != nil {
		fmt.Printf("サーバーエラー: %v\n", err)
	}
}
