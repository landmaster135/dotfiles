# MCPツール実装ガイド

`internal/mcp_infra_official` は公式 `github.com/modelcontextprotocol/go-sdk/mcp` を使用します。`usecases.Service` が adapter を保持し、`infrastructures/official` が SDK のサーバー生成・登録・実行を担当します。業務ロジックは各サービスの `internal/{tool}/usecases` に置きます。

## ツール登録と入力

`official.NewTool` で object 型の入力スキーマを作り、`Service.Official().AddTool` で handler を登録します。`Property` には型、必須、説明、enum、minimum、pattern、配列要素を設定できます。`AddTool` はスキーマを登録時に解決し、呼び出し時に引数を検証します。公式 SDK の `Server.AddTool` 自体は入力を自動検証しません。

handler は `func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error)` です。`request.Params.Arguments` を `encoding/json` で型付き struct にデコードし、任意値はデコード前に既定値を設定します。省略とゼロ値を区別する場合はポインターを使います。結果の `Content` には `&mcp.TextContent{Text: ...}` を設定します。業務エラーは handler から返し、adapter が `IsError` を設定した結果に変換します。

```go
adapter := mcpinfra.NewService(nil).Official()
server := adapter.NewServer("Example", "1.0.0")
tool := official.NewTool("greet", "Return a greeting",
    official.Property{Name: "name", Type: "string", Required: true, Description: "Name"},
)
err := adapter.AddTool(server, tool, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
    var args struct { Name string `json:"name"` }
    if err := json.Unmarshal(req.Params.Arguments, &args); err != nil { return nil, err }
    return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "Hello, " + args.Name}}}, nil
})
```

登録エラーは起動元まで返します。上流のスキーマをそのまま中継する `mcp-remote` は `AddRawTool` を使い、入力検証を上流サーバーに委ねます。

## プロンプト・リソース・起動

`AddPrompt`、`AddResource`、`AddResourceTemplate` には公式 SDK の定義とポインター型 handler を渡します。リソースのバイナリは `ResourceContents.Blob` に生バイト列を設定し、エンコードを SDK に任せます。実装していない購読や通知を宣言しません。

`adapter.Run(ctx, server)` は stdio で実行します。標準出力は JSON-RPC 用に予約し、警告と診断は標準エラーに出します。起動時の認証などで MCP の標準入力を使用しないでください。

## テスト

公式 SDK の `NewInMemoryTransports` でクライアントとサーバーを接続し、`ListTools`、`CallTool`、必要なプロンプトやリソースの一覧・取得を検証します。必須欠落、型・制約違反、既定値、業務エラーを含め、外部 API や DB はモックします。`mcp-remote` は HTTP と SSE の接続・切り替えも検証します。
