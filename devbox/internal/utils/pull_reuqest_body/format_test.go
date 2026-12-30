package pull_request_body

import "testing"

// TestFormat_MemoExamples checks the examples in memo_02.md with shorter feature lists.
func TestFormat_MemoExamples(t *testing.T) {
	tests := []struct{ name, input, want string }{
		{
			name: "case 1: template comments",
			input: "## Summary\n" +
				"<!-- Briefly describe the background and changes in 1-2 sentences. -->\n" +
				"イラスト・音楽制作のワークフロー、Blender 制作スキル、シーングラフ実装を追加します。変更内容は `docs/changelog/v0_0/v0_0_1.md` の v0.0.1 を基にまとめています。\n" +
				"\n" +
				"## Key Changes\n" +
				"<!-- Use the headings below by default; add more if special handling is needed. -->\n" +
				"\n" +
				"### Features\n" +
				"<!-- Use unordered bullets in the format: **<Heading>**: <Brief description>. -->\n" +
				"- **Blender 制作スキル**: モデリング、アニメーション、レンダリング、品質検査、出力などの専門スキルとツールを追加。\n" +
				"- **スキル評価**: サブエージェントの回答を期待結果と比較する評価ワークフローを追加。\n" +
				"\n" +
				"### Improvements\n" +
				"<!-- Use unordered bullets in the format: **<Heading>**: <Brief description>. -->\n" +
				"\n" +
				"### Refactoring\n" +
				"<!-- Use unordered bullets in the format: **<Heading>**: <Brief description>. -->\n" +
				"\n" +
				"### Bug Fixes\n" +
				"<!-- Use unordered bullets in the format: **<Heading>**: <Brief description>. -->\n" +
				"\n" +
				"## Documentation & Coverage\n" +
				"- [ ] 関連ドキュメント (README / docs) を更新\n" +
				"\n" +
				"## Verification\n" +
				"- [ ] CI の確認\n" +
				"\n" +
				"## Related Issues\n" +
				"<!-- Use a format such as closes #123. -->\n",
			want: "## Summary\n" +
				"イラスト・音楽制作のワークフロー、Blender 制作スキル、シーングラフ実装を追加します。変更内容は `docs/changelog/v0_0/v0_0_1.md` の v0.0.1 を基にまとめています。\n" +
				"\n" +
				"## Key Changes\n" +
				"none.\n" +
				"\n" +
				"### Features\n" +
				"- **Blender 制作スキル**: モデリング、アニメーション、レンダリング、品質検査、出力などの専門スキルとツールを追加。\n" +
				"- **スキル評価**: サブエージェントの回答を期待結果と比較する評価ワークフローを追加。\n" +
				"\n" +
				"### Improvements\n" +
				"none.\n" +
				"\n" +
				"### Refactoring\n" +
				"none.\n" +
				"\n" +
				"### Bug Fixes\n" +
				"none.\n" +
				"\n" +
				"## Documentation & Coverage\n" +
				"- [ ] 関連ドキュメント (README / docs) を更新\n" +
				"\n" +
				"## Verification\n" +
				"- [ ] CI の確認\n" +
				"\n" +
				"## Related Issues\n" +
				"none.\n",
		},
		{
			name: "case 2: empty sections without comments",
			input: "## Summary\n" +
				"イラスト・音楽制作のワークフロー、Blender 制作スキル、シーングラフ実装を追加します。変更内容は `docs/changelog/v0_0/v0_0_1.md` の v0.0.1 を基にまとめています。\n" +
				"\n" +
				"## Key Changes\n" +
				"\n" +
				"### Features\n" +
				"- **Blender 制作スキル**: モデリング、アニメーション、レンダリング、品質検査、出力などの専門スキルとツールを追加。\n" +
				"- **スキル評価**: サブエージェントの回答を期待結果と比較する評価ワークフローを追加。\n" +
				"\n" +
				"### Improvements\n" +
				"\n" +
				"### Refactoring\n" +
				"\n" +
				"### Bug Fixes\n" +
				"\n" +
				"## Documentation & Coverage\n" +
				"- [ ] 関連ドキュメント (README / docs) を更新\n" +
				"\n" +
				"## Verification\n" +
				"- [ ] CI の確認\n" +
				"\n" +
				"## Related Issues\n",
			want: "## Summary\n" +
				"イラスト・音楽制作のワークフロー、Blender 制作スキル、シーングラフ実装を追加します。変更内容は `docs/changelog/v0_0/v0_0_1.md` の v0.0.1 を基にまとめています。\n" +
				"\n" +
				"## Key Changes\n" +
				"none.\n" +
				"\n" +
				"### Features\n" +
				"- **Blender 制作スキル**: モデリング、アニメーション、レンダリング、品質検査、出力などの専門スキルとツールを追加。\n" +
				"- **スキル評価**: サブエージェントの回答を期待結果と比較する評価ワークフローを追加。\n" +
				"\n" +
				"### Improvements\n" +
				"none.\n" +
				"\n" +
				"### Refactoring\n" +
				"none.\n" +
				"\n" +
				"### Bug Fixes\n" +
				"none.\n" +
				"\n" +
				"## Documentation & Coverage\n" +
				"- [ ] 関連ドキュメント (README / docs) を更新\n" +
				"\n" +
				"## Verification\n" +
				"- [ ] CI の確認\n" +
				"\n" +
				"## Related Issues\n" +
				"none.\n",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Format(tc.input); got != tc.want {
				t.Fatalf("Format() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFormat(t *testing.T) {
	tests := []struct{ name, input, want string }{
		{"template comments", "## Summary\n<!-- guide -->\n本文\n\n## Key Changes\n<!-- guide -->\n\n### Features\n<!-- guide -->\n- feature\n\n### Improvements\n<!-- guide -->\n\n## Related Issues\n<!-- guide -->\n", "## Summary\n本文\n\n## Key Changes\nnone.\n\n### Features\n- feature\n\n### Improvements\nnone.\n\n## Related Issues\nnone.\n"},
		{"empty sections", "## Key Changes\n\n### Features\n- feature\n\n### Improvements\n\n## Related Issues", "## Key Changes\nnone.\n\n### Features\n- feature\n\n### Improvements\nnone.\n\n## Related Issues\nnone."},
		{"inline and multiline comments", "## Summary\ntext <!-- note -->after\n<!-- multiline\nnote -->\n\n## Empty\n<!-- another\ncomment -->\n", "## Summary\ntext after\n\n## Empty\nnone.\n"},
		{"code is preserved", "## Example\n`<!-- literal -->`\n```md\n## Not a heading\n<!-- literal -->\n```\n    <!-- indented -->\n\n## Empty\n", "## Example\n`<!-- literal -->`\n```md\n## Not a heading\n<!-- literal -->\n```\n    <!-- indented -->\n\n## Empty\nnone.\n"},
		{"empty body", "", ""},
		{"plain text", "plain text", "plain text"},
		{"incomplete comment", "## Summary\n<!-- incomplete", "## Summary\n<!-- incomplete"},
		{"checkbox is content", "## Checks\n- [ ] CI\n", "## Checks\n- [ ] CI\n"},
		{"CRLF", "## Summary\r\n<!-- guide -->\r\ntext\r\n\r\n## Empty", "## Summary\r\ntext\r\n\r\n## Empty\r\nnone."},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Format(tc.input); got != tc.want {
				t.Fatalf("Format() = %q, want %q", got, tc.want)
			}
			if got := Format(tc.want); got != tc.want {
				t.Fatalf("Format() is not idempotent: %q", got)
			}
		})
	}
}
