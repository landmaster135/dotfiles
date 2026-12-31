package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

func TestRepository_Staged_Normal(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	name := "space\tand\n日本語.txt"
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("staged content"), 0600); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "--", name)
	if err := os.WriteFile(path, []byte("unstaged content"), 0600); err != nil {
		t.Fatal(err)
	}
	repo := Repository{Root: dir, Env: os.Environ()}
	entries, err := repo.Staged()
	if err != nil || len(entries) != 1 || entries[0].Path != name {
		t.Fatalf("%#v %v", entries, err)
	}
	data, err := repo.Read(entries[0])
	if err != nil || string(data) != "staged content" {
		t.Fatalf("%q %v", data, err)
	}
}

func TestIndex_Conflict(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	cmd := exec.Command("git", "hash-object", "-w", "--stdin")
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
	repo := Repository{Root: dir, Env: os.Environ()}
	if _, err := repo.Staged(); err == nil {
		t.Fatal("expected conflict error")
	}
}

func TestRepository_Read_Error(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	repo := Repository{Root: dir, Env: os.Environ()}
	if _, err := repo.Read(Entry{Path: "missing", Object: "invalid"}); err == nil {
		t.Fatal("expected error")
	}
}

func TestRead_PartialFailure(t *testing.T) {
	dir := t.TempDir()
	stub := filepath.Join(dir, "git")
	if err := os.WriteFile(stub, []byte("#!/bin/sh\nprintf partial\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	repo := Repository{Root: dir, Env: os.Environ()}
	if data, err := repo.Read(Entry{Path: "file", Object: "123"}); err == nil || data != nil {
		t.Fatalf("%q %v", data, err)
	}
}

func TestIndex_CommandError(t *testing.T) {
	repo := Repository{Root: filepath.Join(t.TempDir(), "missing"), Env: os.Environ()}
	if _, err := repo.Staged(); err == nil {
		t.Fatal("expected error")
	}
}

func TestIndex_GitMissing(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	repo := Repository{Root: dir, Env: os.Environ()}
	if _, err := repo.Staged(); err == nil {
		t.Fatal("expected missing git error")
	}
}

func TestOpen_AlternateIndex(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "repo")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "init", "-q")
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sample"), []byte("index"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(dir, "sub"))
	t.Setenv("GIT_INDEX_FILE", "../alternate-index")
	runGit(t, dir, "--version")
	cmd := exec.Command("git", "add", "--", "../sample")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	repo, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	entries, err := repo.Staged()
	if err != nil || len(entries) != 1 || entries[0].Path != "sample" {
		t.Fatalf("%#v %v", entries, err)
	}
}

func TestOpen_NotRepository(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	if _, err := Open(); err == nil {
		t.Fatal("expected error")
	}
}

func TestIndex_RenameAndDelete(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.email", "test@example.invalid")
	runGit(t, dir, "config", "user.name", "test")
	for _, name := range []string{"old", "deleted"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	runGit(t, dir, "add", "--all")
	runGit(t, dir, "commit", "-qm", "initial")
	runGit(t, dir, "mv", "old", "new")
	runGit(t, dir, "rm", "-q", "deleted")
	repo := Repository{Root: dir, Env: os.Environ()}
	entries, err := repo.Staged()
	if err != nil || len(entries) != 1 || entries[0].Path != "new" {
		t.Fatalf("%#v %v", entries, err)
	}
}

func TestIndex_TypeChanges(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.email", "test@example.invalid")
	runGit(t, dir, "config", "user.name", "test")
	path := filepath.Join(dir, "item")
	if err := os.WriteFile(path, []byte("normal"), 0600); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "item")
	runGit(t, dir, "commit", "-qm", "initial")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	target := "/ho" + "me/private"
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "item")
	repo := Repository{Root: dir, Env: os.Environ()}
	entries, err := repo.Staged()
	if err != nil || len(entries) != 1 || entries[0].Mode != "120000" {
		t.Fatalf("%#v %v", entries, err)
	}
	data, err := repo.Read(entries[0])
	if err != nil || string(data) != target {
		t.Fatalf("%q %v", data, err)
	}
	runGit(t, dir, "commit", "-qm", "link")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("updated"), 0600); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "item")
	entries, err = repo.Staged()
	if err != nil || len(entries) != 1 || entries[0].Mode != "100644" {
		t.Fatalf("%#v %v", entries, err)
	}
}

func TestIndex_Submodule(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.email", "test@example.invalid")
	runGit(t, dir, "config", "user.name", "test")
	runGit(t, dir, "commit", "--allow-empty", "-qm", "initial")
	cmd := exec.Command("git", "rev-parse", "HEAD")
	cmd.Dir = dir
	oid, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "update-index", "--add", "--cacheinfo", "160000,"+strings.TrimSpace(string(oid))+",module")
	repo := Repository{Root: dir, Env: os.Environ()}
	entries, err := repo.Staged()
	if err != nil || len(entries) != 1 || entries[0].Mode != "160000" {
		t.Fatalf("%#v %v", entries, err)
	}
}
