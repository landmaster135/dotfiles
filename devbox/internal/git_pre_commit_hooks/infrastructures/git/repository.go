package git

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// Entry describes a staged index entry.
type Entry struct {
	Path   string
	Mode   string
	Object string
}

// Size returns the staged blob size without loading its contents.
func (r *Repository) Size(entry Entry) (int64, error) {
	out, err := r.run("cat-file", "-s", entry.Object)
	if err != nil {
		return 0, fmt.Errorf("size %q: %w", entry.Path, err)
	}
	size, err := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64)
	if err != nil || size < 0 {
		return 0, fmt.Errorf("invalid blob size for %q", entry.Path)
	}
	return size, nil
}

// Repository reads the index without consulting working-tree contents.
type Repository struct {
	Root string
	Env  []string
}

// Open resolves the working tree while preserving a relative alternate index.
func Open() (*Repository, error) {
	env := os.Environ()
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	cmd.Env = env
	root, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("resolve Git repository: %w", err)
	}
	rootPath := strings.TrimSuffix(string(root), "\n")
	if index, ok := os.LookupEnv("GIT_INDEX_FILE"); ok && !filepath.IsAbs(index) {
		env = append(env, "GIT_INDEX_FILE="+filepath.Join(rootPath, index))
	}
	return &Repository{Root: rootPath, Env: env}, nil
}

func (r *Repository) run(args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir, cmd.Env = r.Root, r.Env
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w", args[0], err)
	}
	return out, nil
}

// Staged returns added and modified index entries; unresolved conflicts fail.
func (r *Repository) Staged() ([]Entry, error) {
	conflicts, err := r.run("ls-files", "--unmerged", "-z")
	if err != nil {
		return nil, err
	}
	if len(conflicts) != 0 {
		return nil, fmt.Errorf("unresolved index conflicts")
	}
	names, err := r.run("diff", "--cached", "--name-only", "-z", "--diff-filter=ACMRT", "--no-renames", "--")
	if err != nil {
		return nil, err
	}
	index, err := r.run("ls-files", "--stage", "-z", "--full-name")
	if err != nil {
		return nil, err
	}
	entries := make(map[string]Entry)
	for _, row := range bytes.Split(index, []byte{0}) {
		if len(row) == 0 {
			continue
		}
		parts := bytes.SplitN(row, []byte{'\t'}, 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid Git index record")
		}
		fields := strings.Fields(string(parts[0]))
		if len(fields) != 3 || fields[2] != "0" {
			return nil, fmt.Errorf("invalid Git index entry")
		}
		path := string(parts[1])
		entries[path] = Entry{Path: path, Mode: fields[0], Object: fields[1]}
	}
	var result []Entry
	for _, raw := range bytes.Split(names, []byte{0}) {
		if len(raw) == 0 {
			continue
		}
		entry, ok := entries[string(raw)]
		if !ok {
			return nil, fmt.Errorf("staged index entry missing: %q", raw)
		}
		result = append(result, entry)
	}
	return result, nil
}

// Read obtains the exact blob referenced by the index.
func (r *Repository) Read(entry Entry) ([]byte, error) {
	out, err := r.run("cat-file", "blob", entry.Object)
	if err != nil {
		return nil, fmt.Errorf("read %q: %w", entry.Path, err)
	}
	return out, nil
}
