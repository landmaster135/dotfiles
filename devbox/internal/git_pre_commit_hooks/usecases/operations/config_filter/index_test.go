package config_filter

import "testing"

func TestFileSkipReason(t *testing.T) {
	for _, tc := range []struct{ path, want string }{
		{".env", ""}, {"dir/.env.example", ""}, {".env.notes.md", ""}, {".env.lock", "lock file"},
		{"config.JSON", ""}, {"x.jsonc", ""}, {"x.yaml", ""}, {"x.YML", ""}, {"Cargo.toml", ""}, {"x.ini", ""}, {"x.conf", ""}, {"x.config", ""}, {"x.properties", ""}, {"x.xml", ""}, {"x.tf", ""}, {"x.tfvars", ""}, {"x.tfstate", ""}, {"x.hcl", ""},
		{"x.config.js", ""}, {"x.config.mjs", ""}, {"x.config.cjs", ""}, {"x.config.ts", ""}, {"x.config.mts", ""}, {"x.config.cts", ""},
		{"Dockerfile", ""}, {"dir/Dockerfile.dev", ""}, {"Dockerfile.prod", ""}, {"Dockerfile.test.variant", ""}, {"Dockerfile.lock", ""}, {"Containerfile", ""}, {".npmrc", ""}, {".yarnrc", ""}, {".gitconfig", ""}, {".netrc", ""}, {"config", ""}, {"credentials", ""}, {"pnpm-workspace.yaml", ""}, {"package.json", ""},
		{"pnpm-lock.yaml", "lock file"}, {"package-lock.json", "lock file"}, {"npm-shrinkwrap.json", "lock file"}, {"GO.SUM", "lock file"}, {"Cargo.lock", "lock file"}, {"yarn.lock", "lock file"}, {"bun.lock", "lock file"}, {"bun.lockb", "lock file"}, {"poetry.lock", "lock file"}, {"uv.lock", "lock file"}, {"composer.lock", "lock file"}, {"Gemfile.lock", "lock file"}, {"pubspec.lock", "lock file"}, {"packages.lock.json", "lock file"}, {".terraform.lock.hcl", "lock file"},
		{"doc.md", "not a configuration file"}, {"test.ts", "not a configuration file"}, {"main.go", "not a configuration file"}, {"main.rs", "not a configuration file"}, {"other.js", "not a configuration file"}, {"foo.unknown", "not a configuration file"}, {"dockerfile", "not a configuration file"}, {"Dockerfilex.dev", "not a configuration file"}, {"dockerfile.dev", "not a configuration file"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			if got := SkipReason(tc.path); got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}
