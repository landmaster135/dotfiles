# Setup Script Forge

## テストカバレッジを測定
初回は `cargo install cargo-llvm-cov` と `rustup component add llvm-tools-preview` で計測ツールを準備してください。`task coverage` は計測用にテストを実行し、`target/coverage/html/index.html` に HTML レポートを生成します。出力先は `task coverage COVERAGE_DIR=任意のディレクトリ` で変更できます。
