package secret_detection

import (
	"reflect"
	"strings"
	"testing"

	"github.com/landmaster135/devbox/internal/git_pre_commit_hooks/usecases/operations/home_paths"
)

func TestImageDigestRanges(t *testing.T) {
	hex := strings.Repeat("01234567"+"89abcdef", 4)
	for _, tc := range []struct {
		name, content string
		count         int
	}{
		{"compose.yaml", "services:\n  app:\n    image: 'repo/name@sha256:" + hex + "'\n", 1},
		{"docker-compose.prod.yml", "services:\n  app: {image: 'repo@sha256:" + hex + "'}\n", 1},
		{"compose.yaml", "services: {app: {'image': 'repo@sha256:" + hex + "'}}\n", 1},
		{"Dockerfile", "FROM --platform=linux/amd64 repo/name@sha256:" + hex + " AS build\n", 1},
		{"Dockerfile.dev", "FROM repo@sha256:" + hex + "\n", 1},
		{"Dockerfile.prod", "FROM repo@sha256:" + hex + "\n", 1},
		{"Containerfile", "from repo@sha256:" + hex + "\n", 1},
		{"compose.yml", "services:\n  app:\n    environment:\n      image: 'repo@sha256:" + hex + "'\n", 0},
		{"compose.yaml", "# image: repo@sha256:" + hex + "\nservices: {}\n", 0},
		{"compose.yaml", "services:\n  app:\n    image: '@sha256:" + hex + "'\n", 0},
		{"compose.yaml", "services:\n  app:\n    image: 'bad image@sha256:" + hex + "'\n", 0},
		{"Dockerfile", "ENV image=repo@sha256:" + hex + "\n", 0},
		{"Dockerfile", "FROM repo@sha256:" + hex[:63] + "\n", 0},
		{"Dockerfile", "FROM repo@sha256:" + hex + "a\n", 0},
		{"Dockerfile", "FROM repo@sha256:" + hex + "#suffix\n", 0},
		{"Dockerfile", "FROM repo@sha256:" + hex[:63] + "g\n", 0},
		{"Dockerfile", "FROM @sha256:" + hex + "\n", 0},
		{"config.yaml", "services:\n  app:\n    image: repo@sha256:" + hex + "\n", 0},
		{"compose.yaml", "", 0},
		{"compose.yaml", "---\n", 0},
		{"compose.yaml", "version: '1'\n", 0},
		{"compose.yaml", "services: []\n", 0},
		{"compose.yaml", "services: {app: invalid}\n", 0},
		{"compose.yaml", "services: {app: {image: [invalid]}}\n", 0},
		{"compose.yaml", "services: {app: {image: repo}}\n", 0},
		{"compose.yaml", "services: [\n", 0},
	} {
		t.Run(tc.name+"/"+string(rune('a'+tc.count)), func(t *testing.T) {
			ranges, err := ImageDigestRanges(tc.name, tc.content)
			invalid := tc.content == "services: {app: {image: [invalid]}}\n"
			if (err != nil) != invalid {
				t.Fatalf("unexpected error: %v", err)
			}
			count := 0
			for _, v := range ranges {
				count += len(v)
			}
			if count != tc.count {
				t.Fatalf("%#v", ranges)
			}
		})
	}
}

func TestImageDigest_InvalidIsScanned(t *testing.T) {
	secret := randomValue()
	for _, tc := range []struct{ name, content string }{
		{"Dockerfile", "FROM repo@sha256:" + secret},
		{"compose.yaml", "services:\n  app:\n    image: 'repo@sha256:" + secret + "'\n"},
		{"compose.yaml", "services:\n  app:\n    environment:\n      image: 'repo@sha256:" + secret + "'\n"},
	} {
		ranges, err := ImageDigestRanges(tc.name, tc.content)
		if err != nil {
			t.Fatal(err)
		}
		got := ScanExcluding(tc.content, ranges)
		if len(ranges) != 0 || len(got) != 1 || !reflect.DeepEqual(got, Scan(tc.content)) {
			t.Fatalf("ranges=%#v findings=%#v", ranges, got)
		}
	}
}

func TestImageDigest_UnicodePosition(t *testing.T) {
	hex := strings.Repeat("01234567"+"89abcdef", 4)
	digest := "@sha256:" + hex
	content := "services: {app: {environment: {VAR: 'repo" + digest + "'}, 日本語: '" + strings.Repeat("漢", 40) + "', image: 'repo" + digest + "'}}"
	ranges, err := ImageDigestRanges("compose.yaml", content)
	if err != nil {
		t.Fatal(err)
	}
	positions := ranges[1]
	if len(positions) != 1 || positions[0][0] != strings.LastIndex(content, digest) || content[positions[0][0]:positions[0][1]] != digest {
		t.Fatalf("%#v", positions)
	}
}

func TestImageDigest_EscapedValueDoesNotHideComment(t *testing.T) {
	hex := strings.Repeat("01234567"+"89abcdef", 4)
	content := "services:\n  app:\n    image: \"repo@sha256:\\x30" + hex[1:] + "\" # repo@sha256:" + hex + "\n"
	if got, err := ImageDigestRanges("compose.yaml", content); err == nil || len(got) != 0 || strings.Contains(err.Error(), hex) {
		t.Fatalf("escaped image must fail safely: %#v %v", got, err)
	}
}

func TestImageDigest_UnsupportedComposeImage(t *testing.T) {
	hex := strings.Repeat("01234567"+"89abcdef", 4)
	for _, content := range []string{
		"services:\n  app:\n    image: >-\n      repo@sha256:" + hex + "\n",
		"services:\n  app:\n    image: \"repo@sha256:\\x30" + hex[1:] + "\"\n",
		"services:\n  app:\n    image: \"repo\\x41\"\n",
		"services: {app: {'image': \"repo\\x41\"}}\n",
		"services: &all\n  app:\n    image: >-\n      repo\n",
		"services:\n  app:\n    image: \"repo\\\n      \"\n",
		"services:\n  app:\n    image:\n      repo\n",
		"services:\n  app:\n    image: repo\n      continuation\n",
		"services: {app: {image: repo\n  continuation}}\n",
		"services:\n  app: {image: repo # comment\n    }\n",
		"services:\n  app:\n    image: repo\n    image: other\n",
		"services: {}\nservices: {}\n",
	} {
		got, err := ImageDigestRanges("compose.yaml", content)
		if err == nil || len(got) != 0 || strings.Contains(err.Error(), hex) {
			t.Fatalf("ranges=%#v err=%v", got, err)
		}
	}
	content := "services:\n  app:\n    image: repo\n    environment:\n      VALUE: \"escaped\\x41\"\n"
	if _, err := ImageDigestRanges("compose.yaml", content); err != nil {
		t.Fatal(err)
	}
}

func TestImageDigest_DockerFromContinuation(t *testing.T) {
	for _, tc := range []struct {
		name, file, content string
		blocked             bool
	}{
		{"from continued", "Dockerfile", "FROM \\\n  repo:latest\n", true},
		{"image continued", "Dockerfile", "FROM repo:\\\n  latest\n", true},
		{"alias continued", "Containerfile", "from repo AS \\\n  build\n", true},
		{"windows escape", "Dockerfile", "# escape=`\nFROM `\n repo\n", true},
		{"crlf", "Dockerfile", "FROM \\\r\n repo\r\n", true},
		{"other instruction", "Dockerfile", "RUN echo \\\n FROM repo\n", false},
		{"comment", "Dockerfile", "# FROM \\\nFROM repo\n", false},
		{"normal", "Dockerfile", "FROM repo AS build\nRUN echo \\\n hello\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ImageDigestRanges(tc.file, tc.content)
			if (err != nil) != tc.blocked {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestImageDigest_AliasesAndEmptyBlocks(t *testing.T) {
	hex := strings.Repeat("01234567"+"89abcdef", 4)
	for _, tc := range []struct{ name, content string }{
		{"service alias", "x: &base {image: \"repo\\x41\"}\nservices: {app: *base}\n"},
		{"service merge", "x: &base {image: 'repo@sha256:" + hex + "'}\nservices: {app: {<<: *base}}\n"},
		{"block service merge", "x: &base {image: repo}\nservices:\n  app:\n    <<: *base\n"},
		{"services alias", "x: &all {app: {image: repo}}\nservices: *all\n"},
		{"services merge", "x: &all {app: {image: repo}}\nservices: {<<: *all}\n"},
		{"root merge", "x: &base {services: {app: {image: repo}}}\n<<: *base\n"},
		{"image alias", "x: &name repo\nservices: {app: {image: *name}}\n"},
		{"empty folded", "services:\n  app:\n    image: >-\n"},
		{"empty literal", "services:\n  app:\n    image: |-\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ranges, err := ImageDigestRanges("compose.yaml", tc.content)
			if err == nil || len(ranges) != 0 || strings.Contains(err.Error(), hex) {
				t.Fatalf("ranges=%#v err=%v", ranges, err)
			}
		})
	}
	content := "x: &unused {image: repo}\nservices: {app: {image: repo}}\n"
	if _, err := ImageDigestRanges("compose.yaml", content); err != nil {
		t.Fatal(err)
	}
}

func TestImageDigest_DoesNotHideOtherValues(t *testing.T) {
	hex := strings.Repeat("01234567"+"89abcdef", 4)
	secret := randomValue()
	root := "/ho" + "me/"
	content := "services:\n  app:\n    image: 'repo@sha256:" + hex + "' # " + secret + "\n    environment:\n      KEY: '" + secret + "'\n      PATH: '" + root + "private'\n    secrets: ['" + secret + "']\n"
	ranges, err := ImageDigestRanges("compose.yaml", content)
	if err != nil {
		t.Fatal(err)
	}
	if got := ScanExcluding(content, ranges); len(got) != 3 {
		t.Fatalf("%#v", got)
	}
	if got := home_paths.Scan(content); len(got) != 1 {
		t.Fatalf("%#v", got)
	}
	line := "FROM repo@sha256:" + hex + " AS build # " + secret
	ranges, err = ImageDigestRanges("Dockerfile", line)
	if err != nil {
		t.Fatal(err)
	}
	if got := ScanExcluding(line, ranges); len(got) != 1 || got[0].Value != secret {
		t.Fatalf("%#v", got)
	}
}

func TestImageDigest_LineScope(t *testing.T) {
	hex := strings.Repeat("01234567"+"89abcdef", 4)
	digest := "@sha256:" + hex
	for _, tc := range []struct {
		name, content string
		count         int
	}{
		{"nested environment", "services:\n  app:\n    environment:\n      image: repo" + digest + "\n", 0},
		{"flow environment", "services: {app: {environment: {image: repo" + digest + "}}}\n", 0},
		{"service flow", "services:\n  app: {environment: {image: repo" + digest + "}, image: repo" + digest + "}\n", 1},
		{"comments", "# image: repo" + digest + "\nservices:\n  app:\n    image: repo" + digest + " # comment\n", 1},
		{"next field", "services:\n  app:\n    image: repo" + digest + "\n    environment:\n      X: value\n", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ranges, err := ImageDigestRanges("compose.yaml", tc.content)
			if err != nil {
				t.Fatal(err)
			}
			count := 0
			for _, spans := range ranges {
				count += len(spans)
			}
			if count != tc.count {
				t.Fatalf("%#v", ranges)
			}
		})
	}
}
