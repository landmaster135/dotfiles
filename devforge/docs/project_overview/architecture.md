# Architecture
## Directory Structure
```txt
forge/
├── Cargo.toml
├── Cargo.lock
├── rust-toolchain.toml
├── rustfmt.toml
├── .gitignore
├── AGENTS.md
├── README.md
├── docs/
├── shared/
│   ├── cli-common/
│   │   ├── Cargo.toml
│   │   └── src/
│   │       ├── lib.rs
│   │       ├── args.rs
│   │       ├── args_test.rs
│   │       ├── output.rs
│   │       ├── output_test.rs
│   │       ├── color.rs
│   │       ├── color_test.rs
│   │       ├── prompt.rs
│   │       └── prompt_test.rs
│   └── infra/
│       ├── fs/
│       │   ├── Cargo.toml
│       │   ├── src/
│       │   │   ├── lib.rs
│       │   │   ├── index.rs
│       │   │   ├── index_test.rs
│       │   │   ├── atomic.rs
│       │   │   ├── atomic_test.rs
│       │   │   ├── path.rs
│       │   │   ├── path_test.rs
│       │   │   ├── walk.rs
│       │   │   ├── walk_test.rs
│       │   │   ├── rename.rs
│       │   │   └── rename_test.rs
│       │   └── tests/
│       │       └── atomic.rs
│       ├── env/
│       │   ├── Cargo.toml
│       │   └── src/
│       │       ├── lib.rs
│       │       └── lib_test.rs
│       ├── logging/
│       │   ├── Cargo.toml
│       │   ├── src/
│       │   │   ├── lib.rs
│       │   │   ├── init.rs
│       │   │   ├── init_test.rs
│       │   │   ├── stderr.rs
│       │   │   ├── stderr_test.rs
│       │   │   ├── file.rs
│       │   │   └── file_test.rs
│       │   └── tests/
│       │       └── file.rs
│       ├── json-file/
│       │   ├── Cargo.toml
│       │   └── src/
│       │       ├── lib.rs
│       │       ├── index.rs
│       │       └── index_test.rs
│       └── sqlite/
│           ├── Cargo.toml
│           └── src/
│               ├── lib.rs
│               ├── conn.rs
│               ├── conn_test.rs
│               ├── migrate.rs
│               └── migrate_test.rs
└── tools/
    ├── todo/
    │   ├── core/
    │   │   ├── Cargo.toml
    │   │   └── src/
    │   │       ├── lib.rs
    │   │       ├── error.rs
    │   │       ├── port.rs
    │   │       ├── testing.rs
    │   │       ├── domain/
    │   │       │   ├── mod.rs
    │   │       │   ├── todo.rs
    │   │       │   └── todo_test.rs
    │   │       └── usecase/
    │   │           ├── mod.rs
    │   │           ├── add_todo.rs
    │   │           ├── add_todo_test.rs
    │   │           ├── list_todos.rs
    │   │           ├── list_todos_test.rs
    │   │           ├── complete_todo.rs
    │   │           └── complete_todo_test.rs
    │   ├── adapter/
    │   │   ├── json-repo/
    │   │   │   ├── Cargo.toml
    │   │   │   └── src/
    │   │   │       ├── lib.rs
    │   │   │       ├── repo.rs
    │   │   │       └── repo_test.rs
    │   │   └── sqlite-repo/
    │   │       ├── Cargo.toml
    │   │       ├── migrations/
    │   │       │   └── 0001_init.sql
    │   │       └── src/
    │   │           ├── lib.rs
    │   │           ├── repo.rs
    │   │           └── repo_test.rs
    │   ├── cli/
    │   │   ├── Cargo.toml
    │   │   ├── src/
    │   │   │   ├── main.rs
    │   │   │   ├── args.rs
    │   │   │   ├── args_test.rs
    │   │   │   ├── config.rs
    │   │   │   ├── config_test.rs
    │   │   │   └── commands/
    │   │   │       ├── mod.rs
    │   │   │       ├── add.rs
    │   │   │       ├── list.rs
    │   │   │       ├── done.rs
    │   │   │       └── edit.rs
    │   │   └── tests/
    │   │       └── cli.rs
    │   ├── web/
    │   │   ├── Cargo.toml
    │   │   ├── src/
    │   │   │   ├── main.rs
    │   │   │   ├── config.rs
    │   │   │   ├── config_test.rs
    │   │   │   └── routes.rs
    │   │   └── tests/
    │   │       └── api.rs
    │   └── gui/
    │       ├── Cargo.toml
    │       ├── tauri.conf.json
    │       ├── src/
    │       │   ├── main.rs
    │       │   ├── config.rs
    │       │   ├── config_test.rs
    │       │   └── commands.rs
    │       └── ui/
    │           └── index.html
    ├── rename/
    │   ├── core/
    │   │   ├── Cargo.toml
    │   │   └── src/
    │   │       ├── lib.rs
    │   │       ├── error.rs
    │   │       ├── port.rs
    │   │       ├── testing.rs
    │   │       ├── domain/
    │   │       │   ├── mod.rs
    │   │       │   ├── rule.rs
    │   │       │   ├── rule_test.rs
    │   │       │   ├── plan.rs
    │   │       │   └── plan_test.rs
    │   │       └── usecase/
    │   │           ├── mod.rs
    │   │           ├── plan_rename.rs
    │   │           ├── plan_rename_test.rs
    │   │           ├── apply_rename.rs
    │   │           ├── apply_rename_test.rs
    │   │           ├── undo_rename.rs
    │   │           └── undo_rename_test.rs
    │   ├── adapter/
    │   │   ├── fs-renamer/
    │   │   │   ├── Cargo.toml
    │   │   │   └── src/
    │   │   │       ├── lib.rs
    │   │   │       ├── renamer.rs
    │   │   │       └── renamer_test.rs
    │   │   └── json-history/
    │   │       ├── Cargo.toml
    │   │       └── src/
    │   │           ├── lib.rs
    │   │           ├── history.rs
    │   │           └── history_test.rs
    │   ├── cli/
    │   │   ├── Cargo.toml
    │   │   ├── src/
    │   │   │   ├── main.rs
    │   │   │   ├── args.rs
    │   │   │   ├── args_test.rs
    │   │   │   ├── config.rs
    │   │   │   └── config_test.rs
    │   │   └── tests/
    │   │       └── cli.rs
    │   └── gui/
    │       ├── Cargo.toml
    │       ├── tauri.conf.json
    │       ├── src/
    │       │   ├── main.rs
    │       │   ├── config.rs
    │       │   ├── config_test.rs
    │       │   └── commands.rs
    │       └── ui/
    │           └── index.html
    └── jsonfmt/
        ├── core/
        │   ├── Cargo.toml
        │   └── src/
        │       ├── lib.rs
        │       ├── error.rs
        │       └── usecase/
        │           ├── mod.rs
        │           ├── format_json.rs
        │           └── format_json_test.rs
        ├── cli/
        │   ├── Cargo.toml
        │   ├── src/
        │   │   ├── main.rs
        │   │   ├── args.rs
        │   │   └── args_test.rs
        │   └── tests/
        │       └── cli.rs
        └── web/
            ├── Cargo.toml
            ├── src/
            │   ├── main.rs
            │   └── routes.rs
            └── tests/
                └── api.rs
```

依存の向きは cli / web / gui -> core -> shared の一方向だけです。

テストの置き場所は2種類です。
- `xxx_test.rs` はユニットテストです。対象ファイルの末尾に `#[cfg(test)] #[path = "xxx_test.rs"] mod tests;` を書くと、private な関数もテストできます。
- `tests/*.rs` は結合テストです。core の公開 API を通したテストや、`assert_cmd` で実際にバイナリを実行するテストを置きます。

`lib.rs`, `main.rs`, `error.rs`, `mod.rs` は、型の定義や他のファイルへの振り分けだけなので、テストファイルは付けていません。

`tools/*` は例です。

## 依存の向き
依存の向きは下記のような感じです。

`shared/infra/` の各クレートは、std と外部クレートだけに依存し、互いには依存しない。
```txt
tools/*/cli ──────────▶ shared/cli-common ──▶ shared/infra/env
tools/*/cli, web, gui ─▶ shared/infra/logging
tools/*/cli, web, gui ─▶ shared/infra/fs
tools/*/adapter ──────▶ shared/infra/json-file
tools/*/adapter ──────▶ shared/infra/sqlite
tools/*/adapter ──────▶ shared/infra/fs
```
