package usecases

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// #==============================================================#
// ##          Tests                                             ##
// #==============================================================#
func TestReadTextFile_Normal(t *testing.T) {
	// テスト用の一時ファイルを作成
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	testContent := "Hello, World!\nThis is a test file."

	err := os.WriteFile(testFile, []byte(testContent), 0644)
	if err != nil {
		t.Fatalf("テストファイルの作成に失敗しました: %v", err)
	}

	// ファイルを読み取り
	result, err := readTextFile(testFile)
	if err != nil {
		t.Fatalf("ReadTextFile()でエラーが発生しました: %v", err)
	}

	if result != testContent {
		t.Errorf("期待される内容と異なります。期待値: %q, 実際の値: %q", testContent, result)
	}
}

func TestReadTextFile_EmptyPath(t *testing.T) {
	result, err := readTextFile("")
	if err != nil {
		t.Fatalf("空のパスでエラーが発生しました: %v", err)
	}

	if result != "" {
		t.Errorf("空のパスの場合は空文字列を返すべきです。実際の値: %q", result)
	}
}

func TestReadTextFile_NonExistentFile(t *testing.T) {
	_, err := readTextFile("non_existent_file.txt")
	if err == nil {
		t.Error("存在しないファイルの場合はエラーを返すべきです")
	}
}

func TestGenerateConfigJS_Normal(t *testing.T) {
	config := DiffConfig{
		LeftText:  "Hello\nWorld",
		RightText: "Hello\nUniverse",
	}

	result := generateConfigJS(config)

	// 期待される内容を確認
	if !strings.Contains(result, "const CONFIG = {") {
		t.Error("CONFIG オブジェクトが含まれていません")
	}

	if !strings.Contains(result, "leftText:") {
		t.Error("leftText プロパティが含まれていません")
	}

	if !strings.Contains(result, "rightText:") {
		t.Error("rightText プロパティが含まれていません")
	}

	// エスケープされた改行が含まれているか確認
	if !strings.Contains(result, "\\n") {
		t.Error("改行文字がエスケープされていません")
	}
}

func TestGenerateConfigJS_EmptyTexts(t *testing.T) {
	config := DiffConfig{
		LeftText:  "",
		RightText: "",
	}

	result := generateConfigJS(config)

	// 空文字列が正しく処理されているか確認
	if !strings.Contains(result, `leftText: ""`) {
		t.Error("空の leftText が正しく処理されていません")
	}

	if !strings.Contains(result, `rightText: ""`) {
		t.Error("空の rightText が正しく処理されていません")
	}
}

func TestEscapeJSString_Normal(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"", `""`},
		{"Hello", `"Hello"`},
		{"Hello\nWorld", `"Hello\nWorld"`},
		{"Hello\tWorld", `"Hello\tWorld"`},
		{`Hello"World`, `"Hello\"World"`},
		{"Hello\\World", `"Hello\\World"`},
		{"Hello\r\nWorld", `"Hello\r\nWorld"`},
	}

	for _, test := range tests {
		result := escapeJSString(test.input)
		if result != test.expected {
			t.Errorf("escapeJSString(%q) = %q, 期待値: %q", test.input, result, test.expected)
		}
	}
}

func TestGenerateHTML_Normal(t *testing.T) {
	tmplStr := `<!DOCTYPE html>
<html>
<head>
    <link rel="stylesheet" href="style.css">
</head>
<body>
    <script src="config.js"></script>
    <script src="script.js"></script>
</body>
</html>`

	data := TemplateData{
		Style:    "body { color: red; }",
		Script:   "console.log('test');",
		ConfigJS: "const CONFIG = {};",
	}

	result, err := generateHTML(tmplStr, data)
	if err != nil {
		t.Fatalf("GenerateHTML()でエラーが発生しました: %v", err)
	}

	// CSS が埋め込まれているか確認
	if !strings.Contains(result, "<style>") {
		t.Error("CSS が埋め込まれていません")
	}

	if !strings.Contains(result, "body { color: red; }") {
		t.Error("CSS の内容が正しく埋め込まれていません")
	}

	// JavaScript が埋め込まれているか確認
	if !strings.Contains(result, "console.log('test');") {
		t.Error("JavaScript が埋め込まれていません")
	}

	if !strings.Contains(result, "const CONFIG = {};") {
		t.Error("設定 JavaScript が埋め込まれていません")
	}

	// 元のリンクタグが削除されているか確認
	if strings.Contains(result, `href="style.css"`) {
		t.Error("元の CSS リンクタグが削除されていません")
	}

	if strings.Contains(result, `src="script.js"`) {
		t.Error("元の JavaScript タグが削除されていません")
	}
}

func TestGenerateHTML_EmptyTemplate(t *testing.T) {
	data := TemplateData{
		Style:    "test",
		Script:   "test",
		ConfigJS: "test",
	}

	result, err := generateHTML("", data)
	if err != nil {
		t.Fatalf("空のテンプレートでエラーが発生しました: %v", err)
	}

	if result != "" {
		t.Error("空のテンプレートの場合は空文字列を返すべきです")
	}
}

func TestDiffConfig_Struct(t *testing.T) {
	config := DiffConfig{
		LeftText:  "test left",
		RightText: "test right",
	}

	if config.LeftText != "test left" {
		t.Error("LeftText が正しく設定されていません")
	}

	if config.RightText != "test right" {
		t.Error("RightText が正しく設定されていません")
	}
}

func TestTemplateData_Struct(t *testing.T) {
	data := TemplateData{
		Style:    "test style",
		Script:   "test script",
		ConfigJS: "test config",
	}

	if data.Style != "test style" {
		t.Error("Style が正しく設定されていません")
	}

	if data.Script != "test script" {
		t.Error("Script が正しく設定されていません")
	}

	if data.ConfigJS != "test config" {
		t.Error("ConfigJS が正しく設定されていません")
	}
}

func TestProcessDiffDreamer_Normal(t *testing.T) {
	files := map[string]string{"left": "Hello\nWorld", "right": "Hello\nUniverse"}
	read := func(path string) (string, error) {
		content, ok := files[path]
		if !ok {
			return "", os.ErrNotExist
		}
		return content, nil
	}
	var gotHTML, gotPath string
	open := func(html, path string) error { gotHTML, gotPath = html, path; return nil }
	template := `<link rel="stylesheet" href="style.css"><script src="config.js"></script><script src="script.js"></script>`
	err := processDiffDreamer("left", "right", "output.html", template, "body { color: red; }", "console.log('test');", read, open)
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "output.html" {
		t.Fatalf("unexpected output path: %q", gotPath)
	}
	for _, want := range []string{"body { color: red; }", "console.log('test');", "const CONFIG = {", `Hello\nWorld`, `Hello\nUniverse`} {
		if !strings.Contains(gotHTML, want) {
			t.Errorf("missing %q in HTML: %s", want, gotHTML)
		}
	}
}

func TestProcessDiffDreamer_ReadErrors(t *testing.T) {
	for _, tt := range []struct{ missing, want string }{{"left", "左側ファイルの読み取りエラー"}, {"right", "右側ファイルの読み取りエラー"}} {
		t.Run(tt.missing, func(t *testing.T) {
			read := func(path string) (string, error) {
				if path == tt.missing {
					return "", os.ErrNotExist
				}
				return "text", nil
			}
			open := func(string, string) error { t.Error("page opened after read error"); return nil }
			err := processDiffDreamer("left", "right", "out", "", "", "", read, open)
			if err == nil || !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestProcessDiffDreamer_EmptyFiles(t *testing.T) {
	read := func(path string) (string, error) {
		if path != "" {
			t.Errorf("unexpected path: %q", path)
		}
		return "", nil
	}
	called := false
	open := func(html, path string) error {
		called = true
		for _, want := range []string{`leftText: ""`, `rightText: ""`} {
			if !strings.Contains(html, want) {
				t.Errorf("missing %q in HTML", want)
			}
		}
		return nil
	}
	err := processDiffDreamer("", "", "out", `<script src="config.js"></script>`, "", "", read, open)
	if err != nil || !called {
		t.Fatalf("page not opened: %v", err)
	}
}

func TestOpenHTMLPage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "output.html")
	var url string
	err := openHTMLPageWithBrowser("<html>test</html>", path, func(got string) error { url = got; return nil })
	if err != nil {
		t.Fatal(err)
	}
	if url != "file://"+path {
		t.Errorf("unexpected URL: %q", url)
	}
	content, err := os.ReadFile(path)
	if err != nil || string(content) != "<html>test</html>" {
		t.Fatalf("unexpected HTML: %q, %v", content, err)
	}
}

func TestOpenHTMLPage_BrowserError(t *testing.T) {
	want := errors.New("browser failed")
	err := openHTMLPageWithBrowser("test", filepath.Join(t.TempDir(), "output.html"), func(string) error { return want })
	if !errors.Is(err, want) {
		t.Fatalf("browser error not returned: %v", err)
	}
}

func TestProcessDiffDreamer_OpenPageError(t *testing.T) {
	want := errors.New("open failed")
	read := func(string) (string, error) { return "", nil }
	open := func(string, string) error { return want }
	err := processDiffDreamer("", "", "", "", "", "", read, open)
	if !errors.Is(err, want) {
		t.Fatalf("page error not returned: %v", err)
	}
}
