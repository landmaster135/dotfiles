package usecases

import (
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/landmaster135/devbox/internal/git_pre_commit_hooks/infrastructures/git"
	"github.com/landmaster135/devbox/internal/git_pre_commit_hooks/usecases/common"
	"github.com/landmaster135/devbox/internal/git_pre_commit_hooks/usecases/operations/config_filter"
	"github.com/landmaster135/devbox/internal/git_pre_commit_hooks/usecases/operations/env_values"
	"github.com/landmaster135/devbox/internal/git_pre_commit_hooks/usecases/operations/home_paths"
	"github.com/landmaster135/devbox/internal/git_pre_commit_hooks/usecases/operations/secret_detection"
)

type Index interface {
	Staged() ([]git.Entry, error)
	Read(git.Entry) ([]byte, error)
	Size(git.Entry) (int64, error)
}

type Service struct {
	Index    Index
	Out, Err io.Writer
	Verbose  bool
}

const imageSizeLimit = 800 * 1024

// Run checks every staged text blob and fails on any finding or read error.
func (s *Service) Run() int {
	entries, err := s.Index.Staged()
	if err != nil {
		fmt.Fprintf(s.Err, "❌ Index error: %v\n\n🚫 FINAL RESULT: COMMIT BLOCKED\n", err)
		return 1
	}
	fmt.Fprintln(s.Out, "🔍 Checking staged files for symbolic links, secrets and forbidden home paths...")
	checked, skipped, failed, detected := 0, 0, 0, 0
	secretCount, pathCount, symlinkCount, imageCount := 0, 0, 0, 0
	for _, entry := range entries {
		if entry.Mode == "120000" {
			data, err := s.Index.Read(entry)
			if err != nil {
				failed++
				fmt.Fprintf(s.Err, "❌ ERROR %q: %v\n", entry.Path, err)
				continue
			}
			checked++
			if s.Verbose {
				fmt.Fprintf(s.Out, "CHECK %q\n", entry.Path)
			}
			if strings.HasPrefix(string(data), "/") || filepath.IsAbs(string(data)) {
				detected++
				symlinkCount++
				fmt.Fprintf(s.Out, "❌ %q: absolute symbolic link is not allowed\n", entry.Path)
			}
			continue
		}
		if entry.Mode == "160000" {
			skipped++
			fmt.Fprintf(s.Out, "ℹ️  SKIP %q: submodule\n", entry.Path)
			continue
		}
		ext := strings.ToLower(filepath.Ext(entry.Path))
		if ext == ".jpg" || ext == ".png" || ext == ".webp" {
			size, err := s.Index.Size(entry)
			if err != nil {
				failed++
				fmt.Fprintf(s.Err, "❌ ERROR %q: %v\n", entry.Path, err)
				continue
			}
			if size >= imageSizeLimit {
				detected++
				imageCount++
				fmt.Fprintf(s.Out, "❌ %q: image size %d bytes exceeds limit (must be less than %d bytes)\n", entry.Path, size, imageSizeLimit)
			}
		}
		if reason := config_filter.SkipReason(entry.Path); reason != "" {
			if ext == ".jpg" || ext == ".png" || ext == ".webp" {
				checked++
				if s.Verbose {
					fmt.Fprintf(s.Out, "CHECK %q\n", entry.Path)
				}
				continue
			}
			skipped++
			fmt.Fprintf(s.Out, "ℹ️  SKIP %q: %s\n", entry.Path, reason)
			continue
		}
		data, err := s.Index.Read(entry)
		if err != nil {
			failed++
			fmt.Fprintf(s.Err, "❌ ERROR %q: %v\n", entry.Path, err)
			continue
		}
		if reason := config_filter.BinaryReason(entry.Path, data); reason != "" {
			skipped++
			fmt.Fprintf(s.Out, "ℹ️  SKIP %q: %s\n", entry.Path, reason)
			continue
		}
		var secrets, paths []common.Finding
		if strings.HasPrefix(filepath.Base(entry.Path), ".env") {
			values, err := env_values.Parse(string(data))
			if err != nil {
				failed++
				fmt.Fprintf(s.Err, "❌ ERROR %q: %v\n", entry.Path, err)
				continue
			}
			for _, value := range values {
				for _, f := range secret_detection.Scan(value.Value) {
					f.Line = value.Line
					f.Column += value.Column - 1
					secrets = append(secrets, f)
				}
				for _, f := range home_paths.Scan(value.Value) {
					f.Line = value.Line
					f.Column += value.Column - 1
					paths = append(paths, f)
				}
			}
		} else {
			ranges, err := secret_detection.ImageDigestRanges(entry.Path, string(data))
			if err != nil {
				failed++
				fmt.Fprintf(s.Err, "❌ ERROR %q: %v\n", entry.Path, err)
				continue
			}
			content := yamlAssignmentValues(entry.Path, string(data))
			content = dockerAssignmentValues(entry.Path, content)
			if strings.EqualFold(filepath.Ext(entry.Path), ".json") {
				secrets = secret_detection.ScanJSONExcluding(content, ranges)
			} else {
				secrets = secret_detection.ScanExcluding(content, ranges)
			}
			paths = home_paths.Scan(string(data))
		}
		checked++
		if s.Verbose {
			fmt.Fprintf(s.Out, "CHECK %q\n", entry.Path)
		}
		for _, f := range secrets {
			detected++
			secretCount++
			masked := f.Value[:3] + strings.Repeat("*", len(f.Value)-3)
			fmt.Fprintf(s.Out, "❌ %q:%d:%d: %s: %s\n", entry.Path, f.Line, f.Column, f.Reason, masked)
		}
		for _, f := range paths {
			detected++
			pathCount++
			fmt.Fprintf(s.Out, "❌ %q:%d:%d: %s: %s\n", entry.Path, f.Line, f.Column, f.Reason, f.Value)
		}
	}
	fmt.Fprintf(s.Out, "\n📊 Summary: Checked: %d, skipped: %d, findings: %d, errors: %d\n", checked, skipped, detected, failed)
	if detected > 0 || failed > 0 {
		fmt.Fprintln(s.Out, "\n❌ COMMIT BLOCKED: Issues detected!")
		if secretCount > 0 || pathCount > 0 || symlinkCount > 0 || imageCount > 0 || failed > 0 {
			fmt.Fprintln(s.Out, "\n💡 Suggestions:")
		}
		if secretCount > 0 {
			fmt.Fprintln(s.Out, "  • Remove secrets from staged files. For test placeholders, replace the whole value including any prefix with repeated characters.")
		}
		if pathCount > 0 {
			fmt.Fprintln(s.Out, "  • Replace forbidden home paths with relative paths, $HOME, or ~.")
		}
		if symlinkCount > 0 {
			fmt.Fprintln(s.Out, "  • Replace absolute symbolic links with relative links or regular files and stage them again.")
		}
		if imageCount > 0 {
			fmt.Fprintln(s.Out, "  • Reduce the image size and stage it again.")
		}
		if failed > 0 {
			fmt.Fprintln(s.Out, "  • Resolve the reported read errors and run the check again.")
		}
		fmt.Fprintln(s.Out, "\n🚫 FINAL RESULT: COMMIT BLOCKED")
		return 1
	}
	fmt.Fprintln(s.Out, "\n✅ FINAL RESULT: COMMIT ALLOWED")
	return 0
}

var dockerAssignment = regexp.MustCompile(`(^|[\s"'\x60(;,])[A-Za-z_][A-Za-z0-9_-]*=`)

// dockerAssignmentValues separates assignment names from values without shifting positions.
func dockerAssignmentValues(path, content string) string {
	if !config_filter.IsDockerfile(path) && filepath.Base(path) != "Containerfile" {
		return content
	}
	data := []byte(content)
	for _, span := range dockerAssignment.FindAllStringIndex(content, -1) {
		if span[1] == len(content) || strings.ContainsRune("= \t\r\n\"'`", rune(content[span[1]])) {
			continue
		}
		data[span[1]-1] = ' '
	}
	return string(data)
}

// yamlAssignmentValues preserves positions while removing list assignment keys.
func yamlAssignmentValues(path, content string) string {
	ext := strings.ToLower(filepath.Ext(path))
	if ext != ".yaml" && ext != ".yml" {
		return content
	}
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		trimmed := strings.TrimLeft(line, " \t")
		prefixLen := 0
		switch {
		case strings.HasPrefix(trimmed, "- "):
			prefixLen = 2
		case strings.HasPrefix(trimmed, "# - "):
			prefixLen = 4
		default:
			continue
		}
		equal := strings.IndexByte(trimmed[prefixLen:], '=')
		if equal < 0 {
			continue
		}
		end := len(line) - len(trimmed) + prefixLen + equal + 1
		lines[i] = strings.Repeat(" ", end) + line[end:]
	}
	return strings.Join(lines, "\n")
}
