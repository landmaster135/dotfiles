# MCP Remote

リモート MCP サーバーのツール一覧と呼び出しを、ローカルの標準入出力 MCP サーバーへ中継します。公式 Go SDK の Streamable HTTP と SSE に対応します。prompt、resource、通知の中継には対応していません。

## ビルドと起動

```sh
go build -o bin/mcp-remote ./cmd/cli/mcp-remote
./bin/mcp-remote -transport http-first https://example.com/mcp
./bin/mcp-remote -transport http-only -allow-http http://localhost:8080/mcp
./bin/mcp-remote -header 'Authorization: Bearer token' https://example.com/mcp
```

Go 標準のフラグ解析を使用するため、オプションは URL より前に指定します。`-transport` は `http-only`、`sse-only`、`http-first`、`sse-first` から選びます。`first` は接続時に第一候補が失敗した場合だけ次の方式を試します。非ローカルの HTTP 接続には `-allow-http` が必要です。

`-header` でカンマ区切りの HTTP ヘッダーを指定できます。OAuth の対話認証は未実装です。認証が必要な場合は事前に取得した認証情報をヘッダーで指定してください。未対応の OAuth 設定を指定した場合はエラーで終了します。
