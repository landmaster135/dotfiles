# 新規 CLI ツールの初期化

新規 CLI ツールを実装するときは、まず `tools/cli-tool-draft/` を複製し、複製先のメインディレクトリ名をツール名にする。以下ではツール名を `example-tool` とする。コマンドは `script/forge/` で実行する。

## 1. 複製先が存在しないことを確認し、ひな形を複製する。

```sh
test ! -e tools/example-tool && cp -R tools/cli-tool-draft tools/example-tool
```

## 2. 複製先のパッケージ名などを変更する。

```sh
sed -i 's/cli-tool-draft/example-tool/g' \
  tools/example-tool/core/Cargo.toml \
  tools/example-tool/cli/Cargo.toml \
  tools/example-tool/cli/src/main.rs
```

## 3. Cargo.toml へ追記する。
`Cargo.toml` のワークスペースメンバーに `tools/example-tool/core` と `tools/example-tool/cli` を追加する。

## 4. 新しいパッケージを確認し、生成または更新された `Cargo.lock` を変更に含める。

```sh
cargo check -p example-tool -p example-tool-core
```

初期化後、ツールの要件に合わせて `core` と `cli` を実装する。
