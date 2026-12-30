# MCPツール実装ガイド（入口）

MCP サーバーは `internal/mcp_infra_official` と公式 Go SDK を使用します。ツール登録、入力検証、結果、stdio の実装方法は [実装ガイド](guide.md) を参照してください。

1. 業務処理を `internal/{tool}/usecases` に置き、`cmd/mcp/{server}` で MCP の入力・出力を変換する。
2. 公式基盤の `Service.Official()` から adapter を取得し、サーバー・ツール・プロンプトを登録する。
3. `cmd/mcp/router.go` に起動経路を追加する。新規サーバーのクライアント設定を追加する場合は `.config/codex/mcp_linux/config.toml` を確認する。
4. in-memory transport でクライアントから一覧取得・正常入力・不正入力を検証する。標準出力には MCP 通信以外を書かない。
