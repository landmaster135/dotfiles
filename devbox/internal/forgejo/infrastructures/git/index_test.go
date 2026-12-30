package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestProvider_GetCurrentBranchFromPath(t *testing.T) {
	root := t.TempDir()
	cmd := exec.Command("git", "init", "-q", root)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, output)
	}
	cmd = exec.Command("git", "-C", root, "symbolic-ref", "HEAD", "refs/heads/feature/test")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git symbolic-ref: %v: %s", err, output)
	}
	branch, err := (&Provider{}).GetCurrentBranchFromPath(root)
	if err != nil || branch != "feature/test" {
		t.Fatalf("branch = %q, err = %v", branch, err)
	}
	for _, args := range [][]string{
		{"-C", root, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "--allow-empty", "-qm", "test"},
		{"-C", root, "tag", "feature/test"},
	} {
		if output, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git: %v: %s", err, output)
		}
	}
	branch, err = (&Provider{}).GetCurrentBranchFromPath(root)
	if err != nil || branch != "feature/test" {
		t.Fatalf("branch with same-named tag = %q, err = %v", branch, err)
	}
	if err := os.WriteFile(filepath.Join(root, ".git", "HEAD"), []byte(strings.Repeat("a", 40)+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := (&Provider{}).GetCurrentBranchFromPath(root); err == nil {
		t.Fatal("detached HEAD should fail")
	}
}

func TestProvider_GetCurrentBranchFromPath_InvalidPath(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "file")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"relative", filepath.Join(root, "missing"), file, root} {
		t.Run(path, func(t *testing.T) {
			if _, err := (&Provider{}).GetCurrentBranchFromPath(path); err == nil {
				t.Fatalf("expected error for %s", path)
			}
		})
	}
}

func TestProvider_GetCurrentBranchFromPath_IgnoresGitEnvironment(t *testing.T) {
	root := t.TempDir()
	other := t.TempDir()
	for _, repo := range []struct{ path, branch string }{{root, "expected"}, {other, "wrong"}} {
		for _, args := range [][]string{{"init", "-q", repo.path}, {"-C", repo.path, "symbolic-ref", "HEAD", "refs/heads/" + repo.branch}} {
			if output, err := exec.Command("git", args...).CombinedOutput(); err != nil {
				t.Fatalf("git: %v: %s", err, output)
			}
		}
	}
	t.Setenv("GIT_DIR", filepath.Join(other, ".git"))
	t.Setenv("GIT_WORK_TREE", other)
	branch, err := (&Provider{}).GetCurrentBranchFromPath(root)
	if err != nil || branch != "expected" {
		t.Fatalf("branch = %q, err = %v; want expected", branch, err)
	}
}
