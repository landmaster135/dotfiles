# Forgejo MCP

Forgejo の Issue 一覧、プルリクエスト一覧、プルリクエスト作成を提供する MCP サーバーです。

## 接続設定と起動

`FORGEJO_HOST`、`FORGEJO_USERNAME`、`FORGEJO_TOKEN` を環境変数または作業ディレクトリの `.env` に設定し、`devbox-mcp-tools forgejo` を実行します。トークンには対象リポジトリの読み取り権限と、PR を作成する場合は書き込み権限が必要です。

Codex の設定例は `.config/agents/codex/mcp_linux/config.toml` の `[mcp_servers.forgejo]` にあります。バイナリのパスを使用環境に合わせ、3 つのプレースホルダーを実際の接続情報に置き換えてください。トークンを公開リポジトリにコミットしないでください。

## ツール

| 名前 | 引数 | 説明 |
|---|---|---|
| `check_connection` | なし | Forgejo のバージョン API に接続できるかを `connected` の真偽値で返します。 |
| `list_issues` | なし | 設定ユーザーのリポジトリ配下の全状態の Issue を取得します。PR は含みません。 |
| `list_pull_requests` | 必須 `repo`、任意 `state`、`page`、`per_page` | 設定ユーザーがオーナーのリポジトリの PR を 1 ページ取得します。`state` は `open`（既定）、`closed`、`all`。`page` は既定 1、`per_page` は既定 30、最大 100。 |
| `create_pull_request` | 必須 `repo`、`title`、`head`、`base`、任意 `body` | 設定ユーザーがオーナーのリポジトリに PR を作成します。 |
| `create_pull_request_with_current_branch` | 必須 `repo`、`title`、`base`、`repo_path`、任意 `body` | ローカル Git リポジトリの現在のブランチを `head` として PR を作成します。`repo_path` は絶対パスです。 |

PR 作成時は本文の HTML コメントを除去し、各 `#` 形式の Markdown 見出しの直下が空の場合は `none.` を補います。子見出しの内容は親見出し直下の内容には含めません。コードブロックとインラインコード内のコメント表記は保持します。空の本文はそのままです。

`check_connection` はバージョン API を呼び出します。通信エラーや不正な応答は `{"connected":false}` になります。ホスト名、ユーザー名、トークン、エラー詳細は返しません。この結果では接続先やアカウントの一致、トークンの有効性や権限は確認できません。

Issue 一覧は Forgejo CLI の `issue list` と同じ処理を利用します。各リポジトリの Issue はページ送りで取得しますが、リポジトリ一覧は Forgejo SDK の既定の 1 ページのみです。

## 使用例と結果

`list_pull_requests` の引数例:

```json
{"repo":"project","state":"open","page":1,"per_page":30}
```

`create_pull_request` の引数例:

```json
{"repo":"project","title":"Fix bug","head":"fix-bug","base":"main","body":"Fixes a bug."}
```

`create_pull_request_with_current_branch` の引数例:

```json
{"repo":"project","title":"Fix bug","base":"main","repo_path":"/home/user/project","body":"Fixes a bug."}
```

現在のブランチはあらかじめ Forgejo に push してください。detached HEAD や Git リポジトリではないパスではエラーになります。`owner` は `FORGEJO_USERNAME` を使い、`draft` は指定できません。

成功時は JSON 形式のテキストを返します。例: `[{"number":7,"title":"Fix bug"}]`。必須引数の欠落、不正なページや API エラーは MCP のエラー結果として返します。例: `page must be positive and per_page must be between 1 and 100`。
