package mcp

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// MCP types in commands must come through mcp_infra_official/usecases.
func TestMCPDependencies(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			importPath, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if strings.HasPrefix(importPath, "github.com/modelcontextprotocol/go-sdk/") ||
				strings.HasPrefix(importPath, "github.com/mark3labs/mcp-go/") ||
				importPath == "github.com/landmaster135/devbox/internal/mcp_infra_official/config" ||
				(strings.HasPrefix(importPath, "github.com/landmaster135/devbox/internal/mcp_infra_official/infrastructures") &&
					!(strings.HasSuffix(path, "_test.go") && importPath == "github.com/landmaster135/devbox/internal/mcp_infra_official/infrastructures/testutil")) {
				t.Errorf("%s imports MCP implementation directly: %s", path, importPath)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
