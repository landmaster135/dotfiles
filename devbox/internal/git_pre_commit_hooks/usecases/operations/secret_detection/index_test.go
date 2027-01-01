package secret_detection

import (
	"math"
	"strings"
	"testing"

	"github.com/landmaster135/devbox/internal/git_pre_commit_hooks/usecases/operations/home_paths"
)

func randomValue() string { return "4Th6Gio8" + "l2fn7F4G" + "bBw7myH2eF" }

func TestScanSecrets_Normal(t *testing.T) {
	value := randomValue()
	if len(value) < minSecretLength || entropy(value) < entropyThreshold {
		t.Fatal("bad test value")
	}
	for _, input := range []string{
		"const key = '" + value + "';", "api_key: " + value,
		"// test dummy " + value, "{\"mcpServers\":{\"env\":\"" + value + "\"}}",
		"'test" + value + "'", "'dummy" + value + "'",
	} {
		f := Scan(input)
		if len(f) != 1 || !strings.HasSuffix(f[0].Value, value) {
			t.Errorf("unexpected findings: %#v", f)
		}
	}
}

func TestScanSecrets_Formats(t *testing.T) {
	value := randomValue()
	for _, tc := range []struct{ name, input string }{
		{"vite.config.ts", "import { defineConfig } from 'vite'; export default defineConfig({ key: '" + value + "' });"},
		{"vitest.config.ts", "export default { test: { token: '" + value + "' } };"},
		{"main.go", "package main\nvar key = \"" + value + "\""},
		{"mcp.json", "{\"mcpServers\":{\"x\":{\"env\":{\"K\":\"" + value + "\"}}}}"},
		{"other.json", "{\"key\":\"" + value + "\"}"},
		{"file.yaml", "key: \"" + value + "\""},
		{".env", "KEY = \"" + value + "\""},
		{"test.txt", "// test dummy \"" + value + "\""},
		{"no-extension", value},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Scan(tc.input)
			if len(got) != 1 || got[0].Value != value {
				t.Fatalf("%#v", got)
			}
		})
	}
}

func TestScanSecrets_Multiple(t *testing.T) {
	a := randomValue()
	b := "sk-" + strings.Repeat("A", 48)
	got := Scan("first: '" + a + "' second: '" + b + "'\nthird: '" + a + "'")
	if len(got) != 3 || got[0].Value != a || got[1].Value != b || got[1].Reason != "known secret pattern" || got[2].Line != 2 {
		t.Fatalf("%#v", got)
	}
	for _, tc := range []struct {
		value float64
		want  bool
	}{{math.Nextafter(entropyThreshold, math.Inf(-1)), false}, {entropyThreshold, true}, {math.Nextafter(entropyThreshold, math.Inf(1)), true}} {
		if isHighEntropy(tc.value) != tc.want {
			t.Fatalf("threshold %v", tc.value)
		}
	}
	known := "ghp_" + randomValue() + "AbCdEf1234"
	if got := Scan(known); len(got) != 1 || got[0].Reason != "known secret pattern" {
		t.Fatalf("duplicate: %#v", got)
	}
}

func TestScanSecrets_ThresholdAndAlphabet(t *testing.T) {
	alphabet := "abcdefghij" + "klmnopqrst"
	for _, tc := range []struct {
		counts []int
		want   int
	}{
		{[]int{24, 6, 8, 24, 17, 7, 9, 7, 23, 13, 3, 18, 6, 10, 4, 16, 4, 10, 17, 15}, 0},
		{[]int{13, 8, 7, 22, 19, 14, 13, 13, 19, 16, 21, 22, 1, 22, 14, 1, 7, 9, 13, 5}, 1},
	} {
		var b strings.Builder
		for i, n := range tc.counts {
			b.WriteString(strings.Repeat(string(alphabet[i]), n))
		}
		if value := b.String(); len(Scan(value)) != tc.want || math.Abs(entropy(value)-entropyThreshold) > 0.00001 {
			t.Fatalf("entropy %v", entropy(value))
		}
	}
	for _, c := range []string{"_", "-", "+", "/", "="} {
		value := randomValue() + c
		if got := Scan(value); len(got) != 1 || got[0].Value != value {
			t.Fatalf("%q: %#v", c, got)
		}
	}
}

func TestScanSecrets_Fixtures(t *testing.T) {
	fixtures := []struct {
		name, input string
		count       int
		reason      string
	}{
		{"url", "https://example.com/path?q=value", 0, ""},
		{"long url", "https://example.com/" + randomValue(), 1, "high entropy"},
		{"identifier", "shortIdentifier", 0, ""},
		{"uuid", "12345678-1234-1234-1234-123456789abc", 0, ""},
		{"hash", "a1b2c3d4" + "e5f6a7b8" + "c9d0e1f2" + "a3b4c5d6", 0, ""},
		{"lock", "name: version-1.2.3\nintegrity: " + randomValue(), 1, "high entropy"},
		{"lock file", "packages:\n  example@1.2.3:\n    resolution:\n      integrity: sha512-" + randomValue() + randomValue() + "\n", 1, "high entropy"},
		{"japanese", "これは通常の文章です。", 0, ""},
		{"english", "this is ordinary text.", 0, ""},
		{"source", "func main() { println(\"hello\") }", 0, ""},
	}
	for _, tc := range fixtures {
		t.Run(tc.name, func(t *testing.T) {
			got := Scan(tc.input)
			if len(got) != tc.count {
				t.Fatalf("got %#v", got)
			}
			if tc.count > 0 && got[0].Reason != tc.reason {
				t.Fatal(got[0].Reason)
			}
		})
	}
}

func TestScanSecrets_PrefixContext(t *testing.T) {
	value := randomValue()
	for _, input := range []string{"import \"github.com/" + "landmaster135/devbox/internal/" + "git_pre_commit_hooks/config\"", "path = \"./" + value + "\""} {
		if got := Scan(input); len(got) != 0 {
			t.Fatalf("%#v", got)
		}
	}
	root := "/ho" + "me/"
	line := "\"./prefix" + root + "private\""
	if len(Scan(line)) != 0 || len(home_paths.Scan(line)) != 1 {
		t.Fatal("home path skipped")
	}
}

func TestScanSecrets_UserHomePath(t *testing.T) {
	path := "/home/user/dotfiles/devbox/pkg/bin/mcp/linux_amd64/devbox-mcp-tools"
	if got := Scan("command = \"" + path + "\""); len(got) != 0 {
		t.Fatalf("ordinary path: %#v", got)
	}
	value := randomValue()
	line := "command = \"/home/user/dotfiles/" + value + "/tool\""
	got := Scan(line)
	if len(got) != 1 || got[0].Value != value || got[0].Column != strings.Index(line, value)+1 {
		t.Fatalf("path component: %#v", got)
	}
	known := "sk-" + strings.Repeat("A", 48)
	got = Scan("command = \"/home/user/dotfiles/" + known + "/tool\"")
	if len(got) != 1 || got[0].Reason != "known secret pattern" {
		t.Fatalf("known secret: %#v", got)
	}
	if len(home_paths.Scan("/home/private/dotfiles/tool")) != 1 {
		t.Fatal("forbidden home path not detected")
	}
}

func TestScanJSONExcluding_PathComponents(t *testing.T) {
	secret := randomValue()
	known := "sk-" + strings.Repeat("A", 48)
	for _, prefix := range []string{"$HOME/", "${HOME}/", "~/", "./", "../", "/"} {
		t.Run(prefix, func(t *testing.T) {
			ordinary := `{"arbitrary":"` + prefix + `dotfiles/.config/agents/codex/hooks/scripts/guard-tmp-output.sh"}`
			if got := ScanJSONExcluding(ordinary, nil); len(got) != 0 {
				t.Fatalf("ordinary path: %#v", got)
			}
			for _, value := range []string{secret, known} {
				for _, input := range []string{
					`{"arbitrary":"` + prefix + `dir/` + value + `/script"}`,
					`{"arbitrary":"` + prefix + `dir/script --token ` + value + `"}`,
				} {
					got := ScanJSONExcluding(input, nil)
					if len(got) != 1 || !strings.Contains(got[0].Value, value) || got[0].Column != strings.Index(input, got[0].Value)+1 {
						t.Fatalf("input %q: %#v", input, got)
					}
				}
			}
		})
	}
}

func TestScanSecrets_AbsolutePathComponents(t *testing.T) {
	secret := randomValue()
	known := "sk-" + strings.Repeat("A", 48)
	for _, tc := range []struct {
		name, input, wantValue, wantReason string
	}{
		{"compose volume", "- ${EXTERNAL_VOLUME_DATA_DIR}/settings_for_cachyos/ComfyUI/output:/root/ComfyUI/output", "", ""},
		{"secret component", "path: /settings_for_cachyos/" + secret + "/output", secret, "high entropy"},
		{"known secret", "path: /settings_for_cachyos/" + known + "/output", "/settings_for_cachyos/" + known + "/output", "known secret pattern"},
		{"neighboring secret", "path: /settings_for_cachyos/ComfyUI/output token: " + secret, secret, "high entropy"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Scan(tc.input)
			if tc.wantValue == "" {
				if len(got) != 0 {
					t.Fatalf("unexpected findings: %#v", got)
				}
				return
			}
			if len(got) != 1 || got[0].Value != tc.wantValue || got[0].Reason != tc.wantReason || got[0].Column != strings.Index(tc.input, tc.wantValue)+1 {
				t.Fatalf("unexpected findings: %#v", got)
			}
		})
	}
	if len(home_paths.Scan("/home/private/settings_for_cachyos/ComfyUI/output")) != 1 {
		t.Fatal("home path skipped")
	}
}

func TestScanSecrets_URLComponents(t *testing.T) {
	secret := randomValue()
	known := "sk-" + strings.Repeat("A", 48)
	for _, tc := range []struct {
		name, input, value, reason string
	}{
		{"modelscope", `"https://modelscope.cn/models/Comfy-Org/Krea-2"`, "", ""},
		{"huggingface", `"https://huggingface.co/Comfy-Org/Krea-2/resolve/main/diffusion_models/krea2_turbo_int8_convrot.safetensors"`, "", ""},
		{"github", `"https://github.com/Comfy-Org/ComfyUI_frontend/issues"`, "", ""},
		{"path secret", `"https://example.com/models/` + secret + `/file"`, secret, "high entropy"},
		{"query secret", `"https://example.com/api?token=` + secret + `&other=abc"`, secret, "high entropy"},
		{"known secret", `"https://example.com/` + known + `"`, "com/" + known, "known secret pattern"},
		{"adjacent secret", `"https://example.com/path" "` + secret + `"`, secret, "high entropy"},
		{"json escaped newline", `"https://modelscope.cn/models/Comfy-Org/Krea-2\n ` + secret + `"`, secret, "high entropy"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Scan(tc.input)
			if tc.value == "" {
				if len(got) != 0 {
					t.Fatalf("unexpected findings: %#v", got)
				}
				return
			}
			if len(got) != 1 || got[0].Value != tc.value || got[0].Reason != tc.reason || got[0].Column != strings.Index(tc.input, tc.value)+1 {
				t.Fatalf("unexpected findings: %#v", got)
			}
		})
	}
	if len(home_paths.Scan(`"https://example.com/home/private/file"`)) != 1 {
		t.Fatal("home path skipped")
	}
}

func TestScanSecrets_Boundaries(t *testing.T) {
	value := randomValue()
	for _, tc := range []struct {
		input string
		want  int
	}{
		{value[:23], 0}, {value[:24], 1}, {value[:25], 1},
		{strings.Repeat("A", 48), 0}, {"", 0},
		{"sk-" + strings.Repeat("A", 48), 1},
		{"sk-" + strings.Repeat("A", 20), 0},
		{"ya29" + "." + strings.Repeat("A", 20), 1},
		{"ya29" + "." + strings.Repeat("A", 18), 0},
	} {
		if got := len(Scan(tc.input)); got != tc.want {
			t.Errorf("length %d: got %d want %d", len(tc.input), got, tc.want)
		}
	}
	if entropy(strings.Repeat("A", 24)) != 0 || entropy(value) < 4.1 {
		t.Fatal("entropy mismatch")
	}
	below := strings.Repeat("abcdefgh", 3)
	if entropy(below) >= entropyThreshold || len(Scan(below)) != 0 {
		t.Fatal("below threshold")
	}
	if entropy(value[:24]) < entropyThreshold || len(Scan(value[:24])) != 1 {
		t.Fatal("above threshold")
	}
}

func TestScanSecrets_Prefixes(t *testing.T) {
	value := randomValue()
	for _, prefix := range []string{"github.com/", "./", "../", "std::", "crate::", "self::", "super::"} {
		line := "import \"" + prefix + value + "\"; const key = '" + value + "'"
		got := Scan(line)
		if len(got) != 1 || got[0].Value != value {
			t.Errorf("%q: got %#v", prefix, got)
		}
	}
	if got := Scan("xxgithub.com/" + value); len(got) == 0 {
		t.Fatal("similar prefix skipped")
	}
}

func TestScanSecrets_AllowedFilenameExtensions_Normal(t *testing.T) {
	filename := "waiNsfwBranchRouwei_ePred1.safetensors"
	secret := randomValue()
	known := "sk-" + strings.Repeat("A", 48)
	for _, tc := range []struct {
		name, input string
		wantValues  []string
	}{
		{"json", `{"model":"` + filename + `"}`, nil},
		{"yaml", "model: models/" + filename, nil},
		{"source", `const model = "C:\\models\\` + filename + `";`, nil},
		{"uppercase extension", strings.ToUpper(filename), nil},
		{"unknown extension", strings.TrimSuffix(filename, ".safetensors") + ".other", []string{strings.TrimSuffix(filename, ".safetensors")}},
		{"extension followed by another extension", filename + ".other", []string{strings.TrimSuffix(filename, ".safetensors")}},
		{"neighboring value", `model: "` + filename + `", key: "` + secret + `"`, []string{secret}},
		{"path directory still checked", secret + "/" + filename, []string{secret + "/"}},
		{"known pattern in filename", known + ".safetensors", []string{known}},
		{"home path component", "/home/user/" + secret + "/" + filename, []string{secret}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Scan(tc.input)
			if len(got) != len(tc.wantValues) {
				t.Fatalf("got %#v, want %v", got, tc.wantValues)
			}
			for i, value := range tc.wantValues {
				if got[i].Value != value || got[i].Column != strings.Index(tc.input, value)+1 {
					t.Errorf("got %#v, want %q at its original column", got[i], value)
				}
			}
		})
	}
	if len(home_paths.Scan("/home/private/"+filename)) != 1 {
		t.Fatal("allowed filename suppressed home path detection")
	}
}
