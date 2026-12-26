# Git pre-commit hooks
Git の pre-commit フックとして、コミット対象の設定ファイルからシークレット候補と禁止ホームパスを検出するツールです。問題の検出時や検査に失敗した場合は、コミットを拒否します。

## 概要
- **シークレット検知**: MCP 設定などの設定ファイルから、既知のキー形式や高エントロピーの文字列を検出します。JSON の構造には依存しません。
- **ホームパス検知**: 設定ファイル内の禁止ホームパスを検出します。
- **検査対象**: Git インデックスにステージされた内容です。作業ツリーにある未ステージの変更は検査しません。

## 機能
### シークレット検知
英数字と `_`、`-`、`+`、`/`、`=` の連続文字列を候補とします。24文字以上の候補を対象に、文字頻度から計算した Shannon エントロピーが **4.1 bits/文字以上**の場合、または既知形式に一致する場合に検出します。24文字未満の候補は既知形式でも検出しません。

`/` で始まる候補は、`/` で区切った各要素について高エントロピー判定を行います。既知形式の検査とホームパス検知は引き続き適用します。先頭が `/` のシークレットも区切られるため、要素が短い場合は高エントロピー検知をすり抜けることがあります。

HTTP・HTTPS URL は、ホスト名やパス、クエリの要素を区切って高エントロピー判定します。URL 内の値も検査し、既知形式の検査とホームパス検知は引き続き適用します。

ファイル内容中の拡張子付きファイル名については、許可リストにある拡張子の場合、そのファイル名部分を高エントロピー判定から除外します。現在の許可拡張子は `.safetensors` です（大文字・小文字を区別しません）。パスのディレクトリ部分や隣接する別の値は引き続き検査し、既知形式の検査とホームパス検知も維持します。許可されていない拡張子は通常どおり検査します。

既知形式には OpenAI API キー、GitHub PAT、Google API キー、Google OAuth トークン、Slack トークンなどがあります。検出結果にはファイル名、行・列、理由とマスクした値を表示します。値の先頭3文字以外は `*` に置き換えます。

次のプレフィックスで始まる文字列は、シークレット検知の対象外です。同じ行にある別の文字列や、ホームパスの検査には適用しません。
- `github.com/`
- `./`、`../`
- `std::`、`crate::`、`self::`、`super::`

テスト用のランダムな値も検出します。プレースホルダーに置き換える場合は、`sk-` などの接頭辞を含む**値全体**を同じ文字の繰り返しにしてください。

`.env` で始まるファイルは代入行の最初の `=` より右側だけを両方の検査に使用します。変数展開やシェル実行は行いません。空行と行頭コメントを除き、代入として解釈できない行、未終端の引用、引用されていない値の途中の引用符は検査エラーとなります。

`.yml`、`.yaml` ファイルでは、行頭の空白に続いて `- ` または `# - ` で始まり、その後に `=` がある行について、最初の `=` より右側だけをシークレット検査します。その他の行は従来どおり検査し、ホームパス検知は行全体に適用します。

Compose のサービスの `image` と Dockerfile / Containerfile の `FROM` にある、イメージ参照の SHA-256 ダイジェスト部分はシークレット検知から除外します。同じファイル内の環境変数やその他の値は引き続き検査します。Compose は YAML パーサーを使わず行単位で判定し、YAML 全体の構文検証は行いません。`image` がエスケープや複数行で記述され、値を安全に特定できない場合は検査エラーとしてコミットを拒否します。エスケープのない1行の `image` に書き換えてください。

Compose のサービス定義に YAML の別名やマージを使っている場合や、サービス定義のフロー形式のマッピングが複数行にわたる場合も、`image` を安全に特定できないため検査エラーとします。設定ファイルのシンボリックリンクは、リンク先文字列をファイル内容として直接検査します。

Dockerfile / Containerfile の `FROM` 命令は1行で記述してください。行継続を使った `FROM` 命令は検査エラーとしてコミットを拒否します。

エントロピーによる判定は完全ではありません。ハッシュや長い識別子などの秘密ではない文字列を検出したり、短い秘密や対象外の文字を含む秘密を見逃したりすることがあります。

### ホームパス検知
ホームディレクトリを直接指定するパスを検査し、禁止パスを検出した場合は、ファイル名、行・列とパスをマスクせずに表示します。`/home/user`、`/home/alice`、`/home/[username]` とその配下は許可します。許可名の直後に別の文字が続く場合は、許可パスとして扱いません。

検出された実際のユーザー固有パスは、相対パス、`$HOME`、`~` などに置き換えてください。

### 対応ファイルと除外対象
- ファイル名が `.env` で始まるファイル、`.json`、`.jsonc`、`.yaml`、`.yml`、`.toml`、`.ini`、`.conf`、`.config`、`.properties`、`.xml`、`.tf`、`.tfvars`、`.tfstate`、`.hcl` を対象にします。これらの拡張子を持つ一般データも対象です。
- `*.config.js`、`*.config.mjs`、`*.config.cjs`、`*.config.ts`、`*.config.mts`、`*.config.cts`、`Dockerfile`、`Containerfile`、`.npmrc`、`.yarnrc`、`.gitconfig`、`.netrc`、`config`、`credentials` も対象です。拡張子は大文字・小文字を区別せず、固定名と `.env` の接頭辞は区別します。
- `*.lock`、`*.lockb`、`*.lock.json`、`*.lock.hcl`、`pnpm-lock.yaml`、`package-lock.json`、`npm-shrinkwrap.json`、`go.sum` はロックファイルとして対象外です。名前の大文字・小文字を区別せず、設定ファイルの条件より優先します。
- 一般の Markdown、ソースコード、テストコード、上記に該当しない独自形式は対象外です。対象外のファイルに含まれるシークレットやホームパスは検出されません。ただし `.env` で始まるファイルは拡張子にかかわらず対象です。
- 画像、動画、アーカイブ、実行ファイル、バイナリ形式の文書・データベースなどは、既知の拡張子を基に除外します。
- NUL を含む内容や不正な UTF-8 も除外します。UTF-16 のテキストは対象外です。有効な UTF-8 と区別できないバイナリはテキストとして扱われる場合があります。
- シンボリックリンクはリンク先をたどらず、ステージされたリンク先文字列を検査します。サブモジュールの内部は検査しません。
- 対象外ファイルは、スキップ理由とともに表示されます。ファイルを読み取れない場合はスキップではなくエラーになります。

## インストール
`devbox` ディレクトリから、既存のビルドスクリプトを実行します。
```bash
./scripts/build/build_git_pre_commit_hooks.sh
```

スクリプトは Linux、Windows、macOS 向けにビルドします。Linux 向けのバイナリは `./pkg/bin/cli/linux_amd64/git-pre-commit-hooks` に出力されます。

手動でビルドする場合:
```bash
go build -o bin/git-pre-commit-hooks ./cmd/cli/git-pre-commit-hooks
```

## 使用方法
### 基本構文
検査する Git リポジトリ内で実行します。
```bash
git-pre-commit-hooks [オプション]
```

開発時は `devbox` ディレクトリから次のように実行できます。
```bash
go run ./cmd/cli/git-pre-commit-hooks
go run ./cmd/cli/git-pre-commit-hooks --verbose
go run ./cmd/cli/git-pre-commit-hooks --version
```

### オプション
| フラグ | 必須 | デフォルト | 説明 |
|---|---|---|---|
| `--verbose` | いいえ | false | 検査対象のファイル名を表示 |
| `--version` | いいえ | false | バージョンを表示 |
| `--help` | いいえ | false | 使用方法を表示 |

以前の `--config-file` と `--dry-run` は使用できません。通常実行ではステージ済みファイルを検査します。

## Git Hook との統合
### 自動セットアップ
Linux 向けバイナリをビルドした後、`devbox` ディレクトリから対象リポジトリを指定して実行します。
```bash
./scripts/initialize/setup-git-pre-commit-hooks.sh /path/to/repository
```

既存の `pre-commit` フックがある場合、スクリプトはバックアップを作成してから置き換えます。既にセットアップ済みの場合も、新しいバイナリをビルドしてから同じスクリプトを実行すると更新できます。

### 手動セットアップ
ビルド済みバイナリを対象リポジトリから実行できる場所に配置し、Git の hooks ディレクトリにある `pre-commit` から呼び出します。Git の `core.hooksPath` を変更している場合も、実際に使われる hooks ディレクトリに配置してください。

## 出力例と終了コード
問題がない場合:
```text
🔍 Checking staged files for secrets and forbidden home paths...

📊 Summary: Checked: 1, skipped: 0, findings: 0, errors: 0

✅ FINAL RESULT: COMMIT ALLOWED
```

シークレット候補を検出した場合の表示形式:
```text
🔍 Checking staged files for secrets and forbidden home paths...
❌ "config.json":1:1: high entropy: ABC*********************

📊 Summary: Checked: 1, skipped: 0, findings: 1, errors: 0

❌ COMMIT BLOCKED: Issues detected!

💡 Suggestions:
  • Remove secrets from staged files. For test placeholders, replace the whole value including any prefix with repeated characters.

🚫 FINAL RESULT: COMMIT BLOCKED
```

ホームパスを検出した場合も、ファイル・行・列とパスを表示して `COMMIT BLOCKED` を返します。読み込み失敗は標準エラー出力に表示し、`errors` 件数に加えます。
- **終了コード 0**: 検出・検査エラーなし、またはヘルプ・バージョン表示。
- **終了コード 1**: シークレット候補または禁止ホームパスの検出、Git やファイルの検査エラー、無効な引数。

## アーキテクチャとカスタマイズ
- `./cmd/cli/git-pre-commit-hooks/main.go`: CLI の引数解析と実行。
- `./internal/git_pre_commit_hooks/infrastructures/git/repository.go`: Git インデックスの列挙と blob 読み込み。
- `./internal/git_pre_commit_hooks/usecases/index.go`: 検査の実行、集計、出力。
- `./internal/git_pre_commit_hooks/usecases/operations/config_filter/`: 設定ファイル・ロックファイル・バイナリの判定。
- `./internal/git_pre_commit_hooks/usecases/operations/env_values/`: `.env` の値と元の位置の取得。
- `./internal/git_pre_commit_hooks/usecases/operations/secret_detection/`: シークレット検知と Docker イメージダイジェストの除外範囲。
- `./internal/git_pre_commit_hooks/usecases/operations/home_paths/`: ホームパス検知。
- `./internal/git_pre_commit_hooks/usecases/common/`: 検出結果などの共通型。

検出条件や除外拡張子を変更する場合は、対応する実装とテスト、上記の説明を合わせて更新してください。

## テスト
`devbox` ディレクトリで実行します。
```bash
go test ./internal/git_pre_commit_hooks/... ./cmd/cli/git-pre-commit-hooks
go test -coverprofile=coverage.out ./internal/git_pre_commit_hooks/... ./cmd/cli/git-pre-commit-hooks
go tool cover -html=coverage.out -o coverage.html
```

テストには、一時 Git リポジトリでのステージ内容の検査と、本ツール自身のソース・ドキュメントの自己検査が含まれます。

## トラブルシューティング
- **Git リポジトリを取得できない**: リポジトリ内で実行しているか、`git` コマンドを利用できるか確認してください。
- **検査エラーになる**: 表示されたファイルとエラーを確認してください。未解決のマージ競合がある場合は、解決してからステージし直してください。
- **検出した内容が作業ツリーと異なる**: ステージ済み内容を検査しています。`git diff --cached` でコミット対象を確認してください。
- **テスト用の値が検出される**: 接頭辞を含めた値全体を同じ文字の繰り返しに置き換えてください。
- **詳細を確認したい**: `--verbose` を指定してください。

## 更新履歴
- **v2.0.0**: 形式に依存しないテキスト検査とステージ済み内容の読み込みに変更。検査エラーを失敗として扱います。
- **v1.1.0**: ホームパス検知とバイナリの除外を追加。
- **v1.0.0**: JSON 設定ファイルのシークレット検知を追加。

## ライセンス
このプロジェクトのライセンスに従います。
