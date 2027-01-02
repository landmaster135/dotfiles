package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestRun_Options(t *testing.T) {
	for _, tc := range []struct {
		args []string
		code int
	}{
		{[]string{"-help"}, 0}, {[]string{"-version"}, 0},
		{[]string{"-bad"}, 1}, {[]string{"unexpected"}, 1},
	} {
		if got := run(tc.args); got != tc.code {
			t.Errorf("%v: %d", tc.args, got)
		}
	}
}

func TestRun_Repository(t *testing.T) {
	dir := t.TempDir()
	cmd := exec.Command("git", "init", "-q", dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v", out, err)
	}
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(old); err != nil {
			t.Error(err)
		}
	})
	if got := run(nil); got != 0 {
		t.Fatal(got)
	}
}

func TestRun_Outside(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	if got := run(nil); got != 1 {
		t.Fatal(got)
	}
}

func TestProcess_Helper(t *testing.T) {
	if os.Getenv("HOOK_TEST_HELPER") != "yes" {
		return
	}
	os.Exit(run(strings.Fields(os.Getenv("HOOK_TEST_ARGS"))))
}

func buildCLI(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "hook")
	cmd := exec.Command("go", "build", "-o", path, ".")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, out)
	}
	return path
}

func TestCLI_GitErrors(t *testing.T) {
	binary := buildCLI(t)
	dir := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	runGit("init", "-q")
	secret := "4Th6Gio8" + "l2fn7F4G" + "bBw7myH2eF"
	secretLine := "credential: '" + secret + "'"
	if err := os.WriteFile(filepath.Join(dir, "a.json"), []byte(secretLine), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "z.json"), []byte("text"), 0600); err != nil {
		t.Fatal(err)
	}
	runGit("add", "--all")
	gitPath, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	shimDir := t.TempDir()
	// Pass the first blob through and simulate a failure for the second.
	marker := filepath.Join(shimDir, "seen")
	script := "#!/bin/sh\nif [ \"$1\" = cat-file ]; then\n  if [ -f \"" + marker + "\" ]; then printf partial; exit 1; fi\n  : > \"" + marker + "\"\nfi\nexec \"" + gitPath + "\" \"$@\"\n"
	if err := os.WriteFile(filepath.Join(shimDir, "git"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(binary)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+shimDir)
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	err = cmd.Run()
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 1 || !strings.Contains(out.String(), "findings: 1, errors: 1") || !strings.Contains(errOut.String(), "ERROR") || strings.Contains(out.String(), "COMMIT ALLOWED") || strings.Contains(out.String(), secret) || strings.Contains(errOut.String(), secret) || strings.Contains(out.String(), secretLine) || strings.Contains(errOut.String(), secretLine) {
		t.Fatalf("%v %q %q", err, out.String(), errOut.String())
	}
	script = "#!/bin/sh\nif [ \"$1\" = ls-files ]; then exit 1; fi\nexec \"" + gitPath + "\" \"$@\"\n"
	if err := os.WriteFile(filepath.Join(shimDir, "git"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	cmd = exec.Command(binary)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+shimDir)
	out.Reset()
	errOut.Reset()
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	err = cmd.Run()
	exit, ok = err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 1 || out.Len() != 0 || !strings.Contains(errOut.String(), "Index error") {
		t.Fatalf("%v %q %q", err, out.String(), errOut.String())
	}
	missing := t.TempDir()
	cmd = exec.Command(binary)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+missing)
	out.Reset()
	errOut.Reset()
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	err = cmd.Run()
	exit, ok = err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 1 || out.Len() != 0 || !strings.Contains(errOut.String(), "resolve Git") {
		t.Fatalf("%v %q %q", err, out.String(), errOut.String())
	}
}

func TestCLI_LongHomePath(t *testing.T) {
	binary := buildCLI(t)
	dir := t.TempDir()
	cmd := exec.Command("git", "init", "-q", dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	path := "/ho" + "me/private"
	content := "first line\n" + strings.Repeat("x", 70000) + path
	if err := os.WriteFile(filepath.Join(dir, "long.json"), []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	cmd = exec.Command("git", "add", "long.json")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	cmd = exec.Command(binary)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 1 || !strings.Contains(stdout.String(), "\"long.json\":2:70001: forbidden home path: "+path) || !strings.Contains(stdout.String(), "COMMIT BLOCKED") || stderr.Len() != 0 {
		t.Fatalf("%v %q %q", err, stdout.String(), stderr.String())
	}
}

func TestCLI_LinkAndModule(t *testing.T) {
	binary := buildCLI(t)
	dir := t.TempDir()
	runGit := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v %s", err, out)
		}
		return string(out)
	}
	runGit("init", "-q")
	runGit("config", "user.email", "test@example.invalid")
	runGit("config", "user.name", "test")
	runGit("commit", "--allow-empty", "-qm", "initial")
	target := "/ho" + "me/private"
	if err := os.Symlink(target, filepath.Join(dir, "image.json")); err != nil {
		t.Fatal(err)
	}
	runGit("add", "image.json")
	oid := strings.TrimSpace(runGit("rev-parse", "HEAD"))
	runGit("update-index", "--add", "--cacheinfo", "160000,"+oid+",module")
	cmd := exec.Command(binary)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 1 || !strings.Contains(string(out), "\"image.json\": absolute symbolic link") || !strings.Contains(string(out), "module\": submodule") || !strings.Contains(string(out), "COMMIT BLOCKED") {
		t.Fatalf("%v %s", err, out)
	}
}

func TestCLI_IndexCases(t *testing.T) {
	binary := buildCLI(t)
	secret := "4Th6Gio8" + "l2fn7F4G" + "bBw7myH2eF"
	t.Run("modified special path", func(t *testing.T) {
		dir := t.TempDir()
		git := func(args ...string) {
			t.Helper()
			cmd := exec.Command("git", args...)
			cmd.Dir = dir
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%v %s", err, out)
			}
		}
		git("init", "-q")
		git("config", "user.email", "test@example.invalid")
		git("config", "user.name", "test")
		name := "space\tline\n日本語.json"
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("safe"), 0600); err != nil {
			t.Fatal(err)
		}
		git("add", "--", name)
		git("commit", "-qm", "initial")
		if err := os.WriteFile(path, []byte(secret), 0600); err != nil {
			t.Fatal(err)
		}
		git("add", "--", name)
		cmd := exec.Command(binary)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 || !strings.Contains(string(out), strconv.Quote(name)) || !strings.Contains(string(out), "COMMIT BLOCKED") {
			t.Fatalf("%v %s", err, out)
		}
	})
	t.Run("conflict", func(t *testing.T) {
		dir := t.TempDir()
		cmd := exec.Command("git", "init", "-q", dir)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
		cmd = exec.Command("git", "hash-object", "-w", "--stdin")
		cmd.Dir = dir
		cmd.Stdin = strings.NewReader("conflict")
		oid, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		cmd = exec.Command("git", "update-index", "--index-info")
		cmd.Dir = dir
		cmd.Stdin = strings.NewReader("100644 " + strings.TrimSpace(string(oid)) + " 1\tconflict.txt\n")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
		cmd = exec.Command(binary)
		cmd.Dir = dir
		var out, errOut bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &errOut
		err = cmd.Run()
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 || out.Len() != 0 || !strings.Contains(errOut.String(), "unresolved index conflicts") {
			t.Fatalf("%v %q %q", err, out.String(), errOut.String())
		}
	})
	t.Run("alternate index in subdirectory", func(t *testing.T) {
		parent := t.TempDir()
		dir := filepath.Join(parent, "repo")
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("git", "init", "-q", dir)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
		sub := filepath.Join(dir, "sub")
		if err := os.Mkdir(sub, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "file.json"), []byte(secret), 0600); err != nil {
			t.Fatal(err)
		}
		env := append(os.Environ(), "GIT_INDEX_FILE=../alternate-index")
		cmd = exec.Command("git", "add", "--", "../file.json")
		cmd.Dir = sub
		cmd.Env = env
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
		cmd = exec.Command(binary)
		cmd.Dir = sub
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 || !strings.Contains(string(out), "file.json") || !strings.Contains(string(out), "COMMIT BLOCKED") {
			t.Fatalf("%v %s", err, out)
		}
	})
}

func TestProcess_Outputs(t *testing.T) {
	secret := "4Th6Gio8" + "l2fn7F4G" + "bBw7myH2eF"
	root := "/ho" + "me/"
	for _, tc := range []struct {
		name, file, content, args string
		code                      int
		stdout, stderr            string
	}{
		{"empty", "", "", "", 0, "COMMIT ALLOWED", ""},
		{"binary", "image.json", "\x00abc", "", 0, "skipped: 1", ""},
		{"nul", "data.json", "ab\x00cd", "", 0, "binary content or non-UTF-8", ""},
		{"bad utf8", "data.json", "\xff", "", 0, "binary content or non-UTF-8", ""},
		{"utf16", "data.json", "\xff\xfeA\x00", "", 0, "binary content or non-UTF-8", ""},
		{"normal file", "file.json", "harmless content", "", 0, "Checked: 1", ""},
		{"secret", "file.config.ts", "\nkey: '" + secret + "'", "-verbose", 1, "\":2:7: high entropy", ""},
		{"secret normal", "file.config.ts", "\nkey: '" + secret + "'", "", 1, "\":2:7: high entropy", ""},
		{"path", "file.json", "\n" + root + "private", "", 1, root + "private", ""},
		{"help", "", "", "-help", 0, "", "Usage of"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			cmd := exec.Command("git", "init", "-q", dir)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%v %s", err, out)
			}
			if tc.file != "" {
				if err := os.WriteFile(filepath.Join(dir, tc.file), []byte(tc.content), 0600); err != nil {
					t.Fatal(err)
				}
				cmd = exec.Command("git", "add", "--", tc.file)
				cmd.Dir = dir
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("%v %s", err, out)
				}
			}
			cmd = exec.Command(os.Args[0], "-test.run=^TestProcess_Helper$")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "HOOK_TEST_HELPER=yes", "HOOK_TEST_ARGS="+tc.args)
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			err := cmd.Run()
			code := 0
			if err != nil {
				if exit, ok := err.(*exec.ExitError); ok {
					code = exit.ExitCode()
				} else {
					t.Fatal(err)
				}
			}
			if code != tc.code || !strings.Contains(stdout.String(), tc.stdout) || !strings.Contains(stderr.String(), tc.stderr) {
				t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
			}
			if tc.stderr == "" && stderr.Len() != 0 || tc.stdout == "" && stdout.Len() != 0 {
				t.Fatalf("unexpected output %q %q", stdout.String(), stderr.String())
			}
			if strings.Contains(stdout.String(), secret) || strings.Contains(stderr.String(), secret) {
				t.Fatal("secret leaked")
			}
			if tc.content != "" && (strings.Contains(stdout.String(), tc.content) || strings.Contains(stderr.String(), tc.content)) {
				t.Fatal("source content leaked")
			}
			if tc.name == "path" && !strings.Contains(stdout.String(), "\":2:1:") {
				t.Fatal(stdout.String())
			}
			if tc.name == "secret" || tc.name == "secret normal" {
				line := strings.TrimPrefix(tc.content, "\n")
				if strings.Contains(stdout.String(), line) || strings.Contains(stderr.String(), line) || !strings.Contains(stdout.String(), secret[:3]+strings.Repeat("*", len(secret)-3)) {
					t.Fatal("incorrect masking or leaked line")
				}
			}
			if tc.name == "nul" || tc.name == "bad utf8" || tc.name == "utf16" {
				if !strings.Contains(stdout.String(), "Checked: 0, skipped: 1, findings: 0, errors: 0") {
					t.Fatal(stdout.String())
				}
			}
		})
	}
	t.Run("error", func(t *testing.T) {
		dir := t.TempDir()
		cmd := exec.Command(os.Args[0], "-test.run=^TestProcess_Helper$")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "HOOK_TEST_HELPER=yes", "GIT_CEILING_DIRECTORIES="+filepath.Dir(dir))
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		err := cmd.Run()
		if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "resolve Git") {
			t.Fatalf("%v %q %q", err, stdout.String(), stderr.String())
		}
	})
}

func TestProcess_StagedContent(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-q")
	path := filepath.Join(dir, "sample.config.ts")
	value := "4Th6Gio8" + "l2fn7F4G" + "bBw7myH2eF"
	if err := os.WriteFile(path, []byte(value), 0600); err != nil {
		t.Fatal(err)
	}
	git("add", "sample.config.ts")
	if err := os.WriteFile(path, []byte("safe"), 0600); err != nil {
		t.Fatal(err)
	}
	runHook := func() (string, error) {
		cmd := exec.Command(os.Args[0], "-test.run=^TestProcess_Helper$")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "HOOK_TEST_HELPER=yes")
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	out, err := runHook()
	if err == nil || strings.Contains(out, value) || !strings.Contains(out, value[:3]+strings.Repeat("*", len(value)-3)) {
		t.Fatalf("%v: %s", err, out)
	}
	git("add", "sample.config.ts")
	if err := os.WriteFile(path, []byte(value), 0600); err != nil {
		t.Fatal(err)
	}
	out, err = runHook()
	if err != nil || !bytes.Contains([]byte(out), []byte("COMMIT ALLOWED")) {
		t.Fatalf("%v: %s", err, out)
	}
}

func TestProcess_Formats(t *testing.T) {
	dir := t.TempDir()
	cmd := exec.Command("git", "init", "-q", dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v", out, err)
	}
	value := "4Th6Gio8" + "l2fn7F4G" + "bBw7myH2eF"
	files := map[string]string{
		"vite.config.ts":   "export default {key: '" + value + "'}",
		"vitest.config.ts": "export default {test: {key: '" + value + "'}}",
		"main.toml":        "package main\nvar key = \"" + value + "\"",
		"mcp.json":         "{\"mcpServers\":{\"x\":{\"env\":{\"K\":\"" + value + "\"}}}}",
		"other.json":       "{\"key\":\"" + value + "\"}",
		"config.yaml":      "key: '" + value + "'",
		".env":             "KEY = '" + value + "'",
		"config":           value,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	cmd = exec.Command("git", "add", "--all")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v", out, err)
	}
	cmd = exec.Command(os.Args[0], "-test.run=^TestProcess_Helper$")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "HOOK_TEST_HELPER=yes")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("expected blocked commit")
	}
	for name := range files {
		if !strings.Contains(string(out), "\""+name+"\":") {
			t.Errorf("missing %q", name)
		}
	}
	if !strings.Contains(string(out), "findings: 8") || strings.Contains(string(out), value) {
		t.Fatalf("unexpected output: %s", out)
	}
}

func TestCLI_ConfigScope(t *testing.T) {
	binary := buildCLI(t)
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	git("init", "-q")
	secret := "4Th6Gio8" + "l2fn7F4G" + "bBw7myH2eF"
	home := "/ho" + "me/"
	hex := strings.Repeat("01234567"+"89abcdef", 4)
	env := "CODEX_BIN=/absolute/path/to/codex\nCODEX_WORKSPACE=" + home + "user/arrgent\nCODEX_HOME_HOST=${HOME}/.codex\n"
	files := map[string]string{".env.example": env, "compose.yaml": "services:\n  app:\n    image: 'repo@sha256:" + hex + "'\n", "pnpm-lock.yaml": secret + " " + home + "private", "notes.md": secret + " " + home + "private", "main.ts": secret + " " + home + "private"}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	git("add", "--all")
	cmd := exec.Command(binary)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "Checked: 2, skipped: 3, findings: 0, errors: 0") {
		t.Fatalf("%v %s", err, out)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env.example"), []byte(env+"KEY='"+secret+"'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	git("add", ".env.example")
	cmd = exec.Command(binary)
	cmd.Dir = dir
	out, err = cmd.CombinedOutput()
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 1 || !strings.Contains(string(out), "\".env.example\":4:6: high entropy") || strings.Contains(string(out), secret) {
		t.Fatalf("%v %s", err, out)
	}
}

func TestCLI_UnsupportedConfig(t *testing.T) {
	binary := buildCLI(t)
	hex := strings.Repeat("01234567"+"89abcdef", 4)
	for _, tc := range []struct{ name, content, want string }{
		{".env.example", "KEY=prefix\"unfinished\n", "unexpected quote"},
		{"compose.yaml", "services:\n  app:\n    image: >-\n      repo@sha256:" + hex + "\n", "unsupported Compose image"},
		{"compose.yaml", "services:\n  app:\n    image: \"repo@sha256:\\x30" + hex[1:] + "\"\n", "unsupported Compose image"},
		{"compose.yaml", "services: {app: {'image': \"repo\\x41\"}}\n", "unsupported Compose image"},
		{"Dockerfile", "FROM \\\n  repo:latest\n", "unsupported multiline Docker FROM"},
		{"compose.yaml", "x: &base {image: \"repo\\x41\"}\nservices: {app: *base}\n", "unsupported Compose service"},
		{"compose.yaml", "x: &base {image: 'repo@sha256:" + hex + "'}\nservices: {app: {<<: *base}}\n", "unsupported Compose service"},
		{"compose.yaml", "services:\n  app:\n    image: >-\n", "unsupported Compose image"},
	} {
		dir := t.TempDir()
		cmd := exec.Command("git", "init", "-q", dir)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
		if err := os.WriteFile(filepath.Join(dir, tc.name), []byte(tc.content), 0600); err != nil {
			t.Fatal(err)
		}
		cmd = exec.Command("git", "add", "--", tc.name)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
		cmd = exec.Command(binary)
		cmd.Dir = dir
		var out, errOut bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &errOut
		err := cmd.Run()
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 || !strings.Contains(out.String(), "errors: 1") || !strings.Contains(out.String(), "COMMIT BLOCKED") || !strings.Contains(errOut.String(), tc.want) || strings.Contains(errOut.String(), hex) || strings.Contains(errOut.String(), tc.content) {
			t.Fatalf("%v %q %q", err, out.String(), errOut.String())
		}
	}
}

func TestCLI_ComposeSymlink(t *testing.T) {
	binary := buildCLI(t)
	for _, tc := range []struct {
		target, want string
		code         int
	}{
		{"foo: [", "COMMIT ALLOWED", 0},
		{"/ho" + "me/private", "absolute symbolic link", 1},
	} {
		t.Run(tc.want, func(t *testing.T) {
			dir := t.TempDir()
			cmd := exec.Command("git", "init", "-q", dir)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%v %s", err, out)
			}
			if err := os.Symlink(tc.target, filepath.Join(dir, "compose.yaml")); err != nil {
				t.Fatal(err)
			}
			cmd = exec.Command("git", "add", "compose.yaml")
			cmd.Dir = dir
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%v %s", err, out)
			}
			cmd = exec.Command(binary)
			cmd.Dir = dir
			out, err := cmd.CombinedOutput()
			code := 0
			if err != nil {
				if exit, ok := err.(*exec.ExitError); ok {
					code = exit.ExitCode()
				} else {
					t.Fatal(err)
				}
			}
			if code != tc.code || !strings.Contains(string(out), tc.want) || strings.Contains(string(out), "invalid Compose YAML") {
				t.Fatalf("%d %s", code, out)
			}
		})
	}
}

func TestCLI_ConfigRenameAndTypeChange(t *testing.T) {
	binary := buildCLI(t)
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	git("init", "-q")
	git("config", "user.email", "test@example.invalid")
	git("config", "user.name", "test")
	secret := "4Th6Gio8" + "l2fn7F4G" + "bBw7myH2eF"
	if err := os.WriteFile(filepath.Join(dir, "old.json"), []byte(secret), 0600); err != nil {
		t.Fatal(err)
	}
	git("add", "old.json")
	git("commit", "-qm", "initial")
	git("mv", "old.json", "new.json")
	cmd := exec.Command(binary)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 1 || !strings.Contains(string(out), "\"new.json\":1:1") {
		t.Fatalf("%v %s", err, out)
	}
	git("commit", "-qm", "rename")
	path := filepath.Join(dir, "new.json")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	target := "/ho" + "me/private"
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
	git("add", "new.json")
	cmd = exec.Command(binary)
	cmd.Dir = dir
	out, err = cmd.CombinedOutput()
	exit, ok = err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 1 || !strings.Contains(string(out), "\"new.json\": absolute symbolic link") || !strings.Contains(string(out), "COMMIT BLOCKED") {
		t.Fatalf("%v %s", err, out)
	}
}

func TestCLI_SymlinkIndexTransitions(t *testing.T) {
	binary := buildCLI(t)
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	check := func(want int, text string) {
		t.Helper()
		cmd := exec.Command(binary, "--verbose")
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		code := 0
		if err != nil {
			if exit, ok := err.(*exec.ExitError); ok {
				code = exit.ExitCode()
			} else {
				t.Fatal(err)
			}
		}
		if code != want || !strings.Contains(string(out), text) {
			t.Fatalf("code=%d output=%s", code, out)
		}
	}
	git("init", "-q")
	git("config", "user.email", "test@example.invalid")
	git("config", "user.name", "test")
	name := "space\tline\n.lock"
	path := filepath.Join(dir, name)
	if err := os.Symlink("/missing", path); err != nil {
		t.Fatal(err)
	}
	git("add", "--", name)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("safe"), 0600); err != nil {
		t.Fatal(err)
	}
	check(1, strconv.Quote(name)+": absolute symbolic link")
	git("commit", "-qm", "link")
	check(0, "COMMIT ALLOWED")
	git("add", "--", name)
	check(0, "COMMIT ALLOWED")
	git("commit", "-qm", "regular")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/missing", path); err != nil {
		t.Fatal(err)
	}
	check(0, "COMMIT ALLOWED")
	git("add", "--", name)
	check(1, strconv.Quote(name)+": absolute symbolic link")
	git("commit", "-qm", "link again")
	git("mv", "--", name, "renamed.png")
	check(1, "\"renamed.png\": absolute symbolic link")
	git("reset", "--hard", "-q", "HEAD")
	git("rm", "-q", "--", name)
	check(0, "COMMIT ALLOWED")
	if err := os.Symlink("../missing", path); err != nil {
		t.Fatal(err)
	}
	git("add", "--", name)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/missing", path); err != nil {
		t.Fatal(err)
	}
	check(0, "COMMIT ALLOWED")
}

func TestProcess_Self(t *testing.T) {
	binary := buildCLI(t)
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, relative := range []string{"cmd/cli/git-pre-commit-hooks", "internal/git_pre_commit_hooks", "docs/project_status/service_summary.md"} {
		source := filepath.Join(root, relative)
		err := filepath.WalkDir(source, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				return nil
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			target := filepath.Join(dir, rel)
			if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			return os.WriteFile(target, data, 0600)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "--all"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	cmd := exec.Command(binary)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("self scan: %v\n%s", err, out)
	}
}
