# webui-dir-inspect
JSON で指定した規則に基づき、ディレクトリ直下の必須ファイル・ディレクトリの欠落と禁止資源の存在を検査します。`--target-dir` で検査対象のディレクトリ、`--target-json` で規則の JSON ファイルを指定します。どちらも必須で、相対パスは実行時のカレントディレクトリを基準に解決します。違反結果のパスは `--target-dir` からの相対パスです。
```bash
webui-dir-inspect --operation=inspect \
  --target-json path/to/spec.json \
  --target-dir path/to/target \
  --json -v
```

開発中は、リポジトリルートから Forge のディレクトリに移動して Cargo で実行できます。
```bash
cd script/forge
cargo run -p webui-dir-inspect -- --operation inspect \
  --target-json "$(git rev-parse --show-toplevel)/webui/docs/project_overview/file-tree-spec.json" \
  --target-dir "$(git rev-parse --show-toplevel)/webui"
```

`cargo run` は必要に応じてビルドしてから実行します。`--` の後ろはツールに渡す引数です。この例では WebUI ディレクトリを検査します。

`--json` は機械処理用の JSON を標準出力に、`--verbose` または `-v` は検査情報を標準エラーに出します。通常は検査結果を標準出力に、エラーを標準エラーに出します。終了コードは違反なし 0、違反あり 1、引数または仕様の不正 2、I/O エラー 3 です。

違反には、規則番号、JSON に書かれた `top_directory`、実際に検査した `directory`、規則の種類（`required`、`forbidden` または `allowed`）、資源の種類（`file` または `directory`）を表示します。許可されない資源は `not_allowed` と表示し、JSON 出力の `pattern` は `null` です。JSON 出力では具体的なディレクトリは `matched_directory`、規則の種類は `rule_type` です。

ルールの `top_directory` と資源名は glob パターンを使えます。`allowed` と `forbidden` の資源種別は `file` または `directory` で指定します。旧形式の `files` と `directories` は仕様エラーになります。対象ディレクトリが存在しない場合、その規則は適用されません。シンボリックリンクは追跡しません。各種類について required の各資源文字列は allowed のいずれかの glob に一致し、forbidden の各資源文字列はいずれの allowed の glob にも一致しない必要があります。required や forbidden が glob の場合は、そのパターン文字列と同一の allowed、またはその文字列に一致する allowed の glob を照合します。glob 同士の一致範囲の包含や重複は判定しません。事前検査では省略された allowed を空集合として扱います。実際の検査では、指定された allowed の種類ごとに、どのパターンにも一致しない資源を違反とします。空リストはその種類のすべての資源を禁止し、種類自体が省略された場合はその種類の許可リストによる検査は行いません。同じ資源が forbidden にも一致する場合は forbidden の違反として報告します。
