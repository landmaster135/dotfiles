package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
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
	os.Exit(run(nil))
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
	path := filepath.Join(dir, "sample.ts")
	value := "4Th6Gio8" + "l2fn7F4G" + "bBw7myH2eF"
	if err := os.WriteFile(path, []byte(value), 0600); err != nil {
		t.Fatal(err)
	}
	git("add", "sample.ts")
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
	git("add", "sample.ts")
	if err := os.WriteFile(path, []byte(value), 0600); err != nil {
		t.Fatal(err)
	}
	out, err = runHook()
	if err != nil || !bytes.Contains([]byte(out), []byte("COMMIT ALLOWED")) {
		t.Fatalf("%v: %s", err, out)
	}
}

func TestProcess_Self(t *testing.T) {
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
	cmd := exec.Command(os.Args[0], "-test.run=^TestProcess_Helper$")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "HOOK_TEST_HELPER=yes")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("self scan: %v\n%s", err, out)
	}
}
