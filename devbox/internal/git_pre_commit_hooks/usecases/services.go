package usecases

import (
	"fmt"
	"io"
	"strings"

	"github.com/landmaster135/devbox/internal/git_pre_commit_hooks/infrastructures/git"
)

type Index interface {
	Staged() ([]git.Entry, error)
	Read(git.Entry) ([]byte, error)
}

type Service struct {
	Index    Index
	Out, Err io.Writer
	Verbose  bool
}

// Run checks every staged text blob and fails on any finding or read error.
func (s *Service) Run() int {
	entries, err := s.Index.Staged()
	if err != nil {
		fmt.Fprintf(s.Err, "❌ Index error: %v\n\n🚫 FINAL RESULT: COMMIT BLOCKED\n", err)
		return 1
	}
	fmt.Fprintln(s.Out, "🔍 Checking staged files for secrets and forbidden home paths...")
	checked, skipped, failed, detected := 0, 0, 0, 0
	secretCount, pathCount := 0, 0
	for _, entry := range entries {
		if entry.Mode == "160000" {
			skipped++
			fmt.Fprintf(s.Out, "ℹ️  SKIP %q: submodule\n", entry.Path)
			continue
		}
		data, err := s.Index.Read(entry)
		if err != nil {
			failed++
			fmt.Fprintf(s.Err, "❌ ERROR %q: %v\n", entry.Path, err)
			continue
		}
		classificationPath := entry.Path
		if entry.Mode == "120000" {
			classificationPath = ""
		}
		if reason := binaryReason(classificationPath, data); reason != "" {
			skipped++
			fmt.Fprintf(s.Out, "ℹ️  SKIP %q: %s\n", entry.Path, reason)
			continue
		}
		checked++
		if s.Verbose {
			fmt.Fprintf(s.Out, "CHECK %q\n", entry.Path)
		}
		secrets := scanSecrets(string(data))
		paths := scanHomePaths(string(data))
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
		if secretCount > 0 || pathCount > 0 || failed > 0 {
			fmt.Fprintln(s.Out, "\n💡 Suggestions:")
		}
		if secretCount > 0 {
			fmt.Fprintln(s.Out, "  • Remove secrets from staged files. For test placeholders, replace the whole value including any prefix with repeated characters.")
		}
		if pathCount > 0 {
			fmt.Fprintln(s.Out, "  • Replace forbidden home paths with relative paths, $HOME, or ~.")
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
