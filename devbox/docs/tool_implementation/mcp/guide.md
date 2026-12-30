# MCPツール実装ガイド

`internal/mcp_infra_official` は公式 `github.com/modelcontextprotocol/go-sdk/mcp` を使用します。`usecases.Service` が adapter を保持し、`infrastructures` が SDK のサーバー生成・登録・実行を担当します。業務ロジックは各サービスの `internal/{tool}/usecases` に置きます。

## ツール登録と入力

`Service.Official().NewTool` で object 型の入力スキーマを作り、同じ adapter の `AddTool` で handler を登録します。MCP の型は `internal/mcp_infra_official/usecases` から参照します。`cmd/mcp` の本番コードは SDK や `infrastructures` を直接 import しません。テストでは、インメモリ接続用の `infrastructures/testutil` のみ利用できます。`Property` には型、必須、説明、enum、minimum、pattern、配列要素を設定できます。`AddTool` はスキーマを登録時に解決し、呼び出し時に引数を検証します。公式 SDK の `Server.AddTool` 自体は入力を自動検証しません。

handler は `func(context.Context, *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error)` です。`request.Params.Arguments` を `encoding/json` で型付き struct にデコードし、任意値はデコード前に既定値を設定します。省略とゼロ値を区別する場合はポインターを使います。結果の `Content` には `&mcpInfraUsecases.TextContent{Text: ...}` を設定します。業務エラーは handler から返し、adapter が `IsError` を設定した結果に変換します。

```go
adapter := mcpInfraUsecases.NewService(nil).Official()
server := adapter.NewServer("Example", "1.0.0")
tool := adapter.NewTool("greet", "Return a greeting",
    mcpInfraUsecases.Property{Name: "name", Type: "string", Required: true, Description: "Name"},
)
err := adapter.AddTool(server, tool, func(ctx context.Context, req *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
    var args struct { Name string `json:"name"` }
    if err := json.Unmarshal(req.Params.Arguments, &args); err != nil { return nil, err }
    return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: "Hello, " + args.Name}}}, nil
})
```

登録エラーは起動元まで返します。上流のスキーマをそのまま中継する `mcp-remote` は `AddRawTool` を使い、入力検証を上流サーバーに委ねます。

## プロンプト・リソース・起動

`AddPrompt`、`AddResource`、`AddResourceTemplate` には `usecases` が公開する定義とポインター型 handler を渡します。リソースのバイナリは `ResourceContents.Blob` に生バイト列を設定し、エンコードを SDK に任せます。実装していない購読や通知を宣言しません。

`adapter.Run(ctx, server)` は stdio で実行します。標準出力は JSON-RPC 用に予約し、警告と診断は標準エラーに出します。起動時の認証などで MCP の標準入力を使用しないでください。

## テスト

インフラ側のテストヘルパーでメモリー内のクライアントとサーバーを接続し、`ListTools`、`CallTool`、必要なプロンプトやリソースの一覧・取得を検証します。必須欠落、型・制約違反、既定値、業務エラーを含め、外部 API や DB はモックします。`mcp-remote` は HTTP と SSE の接続・切り替えも検証します。
