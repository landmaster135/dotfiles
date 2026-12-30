---
name: codex-mcp-reload
description: Reload Codex MCP server configuration and verify the tool list after reopening a thread. Use when a rebuilt or reconfigured MCP server's tools are missing or stale in Codex.
---

# Codex の MCP ツールを再読込する

共有 app-server の MCP 設定を再読込し、対象スレッドを開き直した後にツール一覧を確認する。再読込の受付と、スレッドで新しいツールを利用できることは別の結果として扱う。

## 再読込

1. 可能なら対象 MCP サーバー名と、追加・変更されたツール名を確認する。サーバー側をビルド・設定変更した場合は、その変更が完了していることを確認する。既に分かっている情報を再質問しない。
2. ローカル共有 app-server に対し `go run <skill-dir>/scripts/mcp_reload.go reload` を実行する。この操作は読み込み済みの全スレッドに再読込を予約する。既存の app-server や MCP プロセスを kill したり、daemon を再起動したりしない。
3. 受付成功後、**対象スレッドを一度閉じ、同じスレッドを開き直す**ようユーザーに伝える。受付だけでは更新完了と報告しない。ツール一覧は次のターンで更新される場合があるため、開き直した後にメッセージを送ってもらい、そのターンで検証する。

## 開き直した後の確認

1. 対象スレッドで `go run <skill-dir>/scripts/mcp_reload.go status --server <server-name>` を実行し、そのスレッドの MCP ツール一覧と接続状態を取得する。サーバー名の指定がない場合は `status` だけを実行して一覧を確認する。特定ツールの存在確認は `--tool <tool-name>` を追加する。名前は MCP サーバー内の名称を指定する。複数環境で同名サーバーがある場合は `--environment-id <id>` を指定し、結果の `environmentId` を確認する。省略時は app-server の従来の名前解決が使われ、対象環境を確定できない場合がある。接続状態が `connected` 以外または不明なら、ツール名が一覧にあっても接続済みとは報告しない。
2. そのスレッドでモデルが実際に利用可能なツール一覧も確認する。対象ツールを呼び出してよい場合のみ動作確認する。副作用のあるツールは一覧確認だけで済ませる。
3. 対象ツールの登録を確認できた場合のみ完了と報告する。スレッドの一覧にあるのにモデル側にない場合、または一覧自体が古い場合は、その違いと未確認事項を報告する。再読込の受付やバイナリ単体の一覧をもってスレッドの更新成功とみなさない。

## 制約と失敗時

- 補助スクリプトは `CODEX_HOME` または `~/.codex` のローカル app-server 制御ソケットを使う。`status` は `CODEX_THREAD_ID` を使い、未設定なら `--thread-id` を指定する。別の app-server に接続している場合は、対象が一致すると確認できない限り操作しない。
- ソケットへの接続がサンドボックスで拒否された場合は、必要な権限での実行を求める。再読込エラー、権限拒否、ソケット不在、対象スレッドやツール不明時は、成功を推測せず原因と次の確認事項を報告する。再読込 RPC のエラー時も他のスレッドに部分的に予約された可能性があるため、自動で再試行しない。daemon の停止・再起動を代替として自動実行しない。
- MCP の環境変数、認証情報やツール引数を出力しない。スクリプトは接続状態とツール名だけを表示する。

## 解決しない場合の参考資料

- [Codex app-server の MCP 状態確認・設定再読込](https://github.com/openai/codex/blob/main/codex-rs/app-server/README.md#mcp-server-status)： スレッド単位の一覧取得と再読込 API の仕様。
- [Need way to hot-load local MCP changes into existing Codex thread](https://github.com/openai/codex/issues/20605)： 既存スレッドに変更後のツールが反映されない問題と調査状況。
- [Stale MCP Tool Schema After Server Restart](https://github.com/openai/codex/issues/19155)： サーバー再起動後も古いツール定義が残る事例。
