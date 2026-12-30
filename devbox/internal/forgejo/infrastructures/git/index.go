package git

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Provider はローカル Git リポジトリの現在のブランチを取得します。
type Provider struct{}

func (p *Provider) GetCurrentBranchFromPath(path string) (string, error) {
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("repo_path must be an absolute path: %s", path)
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("cannot access repo_path: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("repo_path must be a directory: %s", path)
	}
	if _, err := os.Stat(filepath.Join(path, ".git")); err != nil {
		return "", fmt.Errorf("repo_path is not a Git repository root: %w", err)
	}
	cmd := exec.Command("git", "symbolic-ref", "--quiet", "HEAD")
	cmd.Dir = path
	// 親プロセスの Git 設定が指定リポジトリを上書きしないようにする。
	for _, variable := range os.Environ() {
		key, _, _ := strings.Cut(variable, "=")
		if !strings.HasPrefix(strings.ToUpper(key), "GIT_") {
			cmd.Env = append(cmd.Env, variable)
		}
	}
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("cannot get current branch from %s; ensure it is a Git repository and HEAD is not detached: %w", path, err)
	}
	ref := strings.TrimSpace(string(output))
	branch, ok := strings.CutPrefix(ref, "refs/heads/")
	if !ok || branch == "" {
		return "", fmt.Errorf("HEAD does not point to a branch: %s", ref)
	}
	return branch, nil
}
