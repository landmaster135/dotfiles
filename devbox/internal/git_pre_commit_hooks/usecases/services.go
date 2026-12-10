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
		fmt.Fprintf(s.Err, "Index error: %v\n", err)
		return 1
	}
	checked, skipped, failed, detected := 0, 0, 0, 0
	for _, entry := range entries {
		if entry.Mode == "160000" {
			skipped++
			fmt.Fprintf(s.Out, "SKIP %q: submodule\n", entry.Path)
			continue
		}
		data, err := s.Index.Read(entry)
		if err != nil {
			failed++
			fmt.Fprintf(s.Err, "ERROR %q: %v\n", entry.Path, err)
			continue
		}
		classificationPath := entry.Path
		if entry.Mode == "120000" {
			classificationPath = ""
		}
		if reason := binaryReason(classificationPath, data); reason != "" {
			skipped++
			fmt.Fprintf(s.Out, "SKIP %q: %s\n", entry.Path, reason)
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
			masked := f.Value[:3] + strings.Repeat("*", len(f.Value)-3)
			fmt.Fprintf(s.Out, "%q:%d:%d: %s: %s\n", entry.Path, f.Line, f.Column, f.Reason, masked)
		}
		for _, f := range paths {
			detected++
			fmt.Fprintf(s.Out, "%q:%d:%d: %s: %s\n", entry.Path, f.Line, f.Column, f.Reason, f.Value)
		}
	}
	fmt.Fprintf(s.Out, "Checked: %d, skipped: %d, findings: %d, errors: %d\n", checked, skipped, detected, failed)
	if detected > 0 || failed > 0 {
		fmt.Fprintln(s.Out, "COMMIT BLOCKED")
		if detected > 0 {
			fmt.Fprintln(s.Out, "For test placeholders, replace the whole value including any prefix with repeated characters.")
		}
		return 1
	}
	fmt.Fprintln(s.Out, "COMMIT ALLOWED")
	return 0
}
