package config_filter

import (
	"path/filepath"
	"strings"
)

func IsDockerfile(path string) bool {
	name := filepath.Base(path)
	return name == "Dockerfile" || strings.HasPrefix(name, "Dockerfile.")
}

func SkipReason(path string) string {
	name := filepath.Base(path)
	lower := strings.ToLower(name)
	if IsDockerfile(path) {
		return ""
	}
	for _, suffix := range []string{".lock", ".lockb", ".lock.json", ".lock.hcl"} {
		if strings.HasSuffix(lower, suffix) {
			return "lock file"
		}
	}
	for _, lock := range []string{"pnpm-lock.yaml", "package-lock.json", "npm-shrinkwrap.json", "go.sum"} {
		if lower == lock {
			return "lock file"
		}
	}
	if strings.HasPrefix(name, ".env") {
		return ""
	}
	for _, fixed := range []string{"Containerfile", ".npmrc", ".yarnrc", ".gitconfig", ".netrc", "config", "credentials"} {
		if name == fixed {
			return ""
		}
	}
	for _, suffix := range []string{".config.js", ".config.mjs", ".config.cjs", ".config.ts", ".config.mts", ".config.cts", ".json", ".jsonc", ".yaml", ".yml", ".toml", ".ini", ".conf", ".config", ".properties", ".xml", ".tf", ".tfvars", ".tfstate", ".hcl"} {
		if strings.HasSuffix(lower, suffix) {
			return ""
		}
	}
	return "not a configuration file"
}
