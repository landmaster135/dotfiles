package usecases

import (
	"bytes"
	"strings"
	"testing"

	"github.com/landmaster135/devbox/internal/git_pre_commit_hooks/infrastructures/git"
)

type trackingIndex struct {
	entries []git.Entry
	data    map[string][]byte
	reads   []string
}

func (i *trackingIndex) Staged() ([]git.Entry, error) { return i.entries, nil }
func (i *trackingIndex) Size(e git.Entry) (int64, error) {
	data, err := i.Read(e)
	return int64(len(data)), err
}
func (i *trackingIndex) Read(e git.Entry) ([]byte, error) {
	i.reads = append(i.reads, e.Path)
	return i.data[e.Path], nil
}

func TestService_ConfigurationScope(t *testing.T) {
	secret := randomValue()
	home := "/ho" + "me/private"
	index := &trackingIndex{data: map[string][]byte{"settings.json": []byte(secret + " " + home)}}
	for _, name := range []string{"notes.md", "main.go", "sample.ts", "pnpm-lock.yaml", "package-lock.json", "Cargo.lock", "go.sum", "settings.json"} {
		index.entries = append(index.entries, git.Entry{Path: name})
		if name != "settings.json" {
			index.data[name] = []byte(secret + " " + home)
		}
	}
	var out, errOut bytes.Buffer
	service := Service{Index: index, Out: &out, Err: &errOut}
	if service.Run() != 1 || len(index.reads) != 1 || index.reads[0] != "settings.json" || !strings.Contains(out.String(), "Checked: 1, skipped: 7, findings: 2, errors: 0") || !strings.Contains(out.String(), home) || strings.Contains(out.String(), secret) {
		t.Fatalf("reads=%#v stdout=%q stderr=%q", index.reads, out.String(), errOut.String())
	}
}

func TestService_JSONPaths(t *testing.T) {
	secret := randomValue()
	for _, tc := range []struct {
		name, content string
		code          int
	}{
		{"ordinary", `{"anything":"$HOME/dotfiles/.config/agents/codex/hooks/scripts/guard-tmp-output.sh"}`, 0},
		{"path secret", `{"anything":"./dir/` + secret + `/script"}`, 1},
		{"argument secret", `{"anything":"${HOME}/bin/script --token ` + secret + `"}`, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			idx := &trackingIndex{entries: []git.Entry{{Path: "hooks.json"}}, data: map[string][]byte{"hooks.json": []byte(tc.content)}}
			var out, errOut bytes.Buffer
			service := Service{Index: idx, Out: &out, Err: &errOut}
			if code := service.Run(); code != tc.code || errOut.Len() != 0 || strings.Contains(out.String(), secret) {
				t.Fatalf("code=%d stdout=%q stderr=%q", code, out.String(), errOut.String())
			}
		})
	}
}

func TestService_EnvPathsAndErrors(t *testing.T) {
	secret := randomValue()
	root := "/ho" + "me/"
	for _, tc := range []struct {
		name, content string
		code          int
		want, wantErr string
	}{
		{"examples", "CODEX_BIN=/absolute/path/to/codex\nCODEX_WORKSPACE=" + root + "user/arrgent\nCODEX_HOME_HOST=${HOME}/.codex", 0, "findings: 0", ""},
		{"secret", "# note\nKEY='" + secret + "'", 1, "\":2:6: high entropy", ""},
		{"home", "PATH=" + root + "private", 1, "\":1:6: forbidden home path", ""},
		{"invalid", "BAD='" + secret, 1, "errors: 1", "line 1: unterminated quoted value"},
		{"missing equal", "oops", 1, "errors: 1", "line 1: expected an assignment"},
		{"quote inside", "KEY=prefix\"unfinished", 1, "errors: 1", "line 1: unexpected quote in unquoted value"},
		{"bad later", "A=x\nBAD '" + secret + "'", 1, "errors: 1", "line 2: expected an assignment"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			idx := &trackingIndex{entries: []git.Entry{{Path: ".env.example"}}, data: map[string][]byte{".env.example": []byte(tc.content)}}
			var out, errOut bytes.Buffer
			service := Service{Index: idx, Out: &out, Err: &errOut}
			code := service.Run()
			if code != tc.code || !strings.Contains(out.String(), tc.want) || !strings.Contains(errOut.String(), tc.wantErr) || strings.Contains(errOut.String(), secret) || strings.Contains(out.String(), secret) {
				t.Fatalf("code=%d stdout=%q stderr=%q", code, out.String(), errOut.String())
			}
			if tc.wantErr != "" {
				lines := strings.Split(tc.content, "\n")
				badLine := lines[len(lines)-1]
				if strings.Contains(out.String(), badLine) || strings.Contains(errOut.String(), badLine) {
					t.Fatalf("invalid source line leaked: stdout=%q stderr=%q", out.String(), errOut.String())
				}
			}
		})
	}
}

func TestService_UnsupportedCompose(t *testing.T) {
	hex := strings.Repeat("01234567"+"89abcdef", 4)
	for _, content := range []string{
		"services:\n  app:\n    image: >-\n      repo@sha256:" + hex + "\n",
		"services:\n  app:\n    image: \"repo@sha256:\\x30" + hex[1:] + "\"\n",
	} {
		idx := &trackingIndex{entries: []git.Entry{{Path: "compose.yaml"}}, data: map[string][]byte{"compose.yaml": []byte(content)}}
		var out, errOut bytes.Buffer
		service := Service{Index: idx, Out: &out, Err: &errOut}
		if service.Run() != 1 || !strings.Contains(out.String(), "errors: 1") || !strings.Contains(out.String(), "COMMIT BLOCKED") || !strings.Contains(errOut.String(), "unsupported Compose image") || strings.Contains(errOut.String(), hex) {
			t.Fatalf("%q %q", out.String(), errOut.String())
		}
	}
}

func TestService_ComposeSymlink(t *testing.T) {
	root := "/ho" + "me/"
	for _, tc := range []struct {
		target string
		code   int
		want   string
	}{
		{"foo: [", 0, "COMMIT ALLOWED"},
		{"../missing", 0, "COMMIT ALLOWED"},
		{root + "private", 1, "absolute symbolic link"},
	} {
		t.Run(tc.target, func(t *testing.T) {
			idx := &trackingIndex{entries: []git.Entry{{Path: "compose.yaml", Mode: "120000"}}, data: map[string][]byte{"compose.yaml": []byte(tc.target)}}
			var out, errOut bytes.Buffer
			service := Service{Index: idx, Out: &out, Err: &errOut}
			if code := service.Run(); code != tc.code || !strings.Contains(out.String(), tc.want) || errOut.Len() != 0 {
				t.Fatalf("%d %q %q", code, out.String(), errOut.String())
			}
		})
	}
}

func TestService_ConfigBothChecks(t *testing.T) {
	secret := randomValue()
	home := "/ho" + "me/private"
	for _, name := range []string{"settings.json", "settings.yaml", "settings.toml", "app.config.ts", "computers/game_dev_bevy_ubuntu/Dockerfile.dev", "Dockerfile.prod", "Dockerfile.png", "Dockerfile.lock"} {
		t.Run(name, func(t *testing.T) {
			idx := &trackingIndex{entries: []git.Entry{{Path: name}}, data: map[string][]byte{name: []byte("key: '" + secret + "'\npath: '" + home + "'")}}
			var out, errOut bytes.Buffer
			service := Service{Index: idx, Out: &out, Err: &errOut}
			if service.Run() != 1 || !strings.Contains(out.String(), "findings: 2") || !strings.Contains(out.String(), home) || !strings.Contains(out.String(), secret[:3]+strings.Repeat("*", len(secret)-3)) || errOut.Len() != 0 {
				t.Fatalf("%q %q", out.String(), errOut.String())
			}
		})
	}
}

func TestService_DockerAssignments(t *testing.T) {
	secret := randomValue()
	for _, tc := range []struct {
		name, content, want string
		code                int
	}{
		{"ordinary assignments", "ENV DEBIAN_FRONTEND=noninteractive\nRUN printf '%s\\n' \\\n 'XDG_RUNTIME_DIR=/run/user/1000' \\\n 'WAYLAND_DISPLAY=wayland-1'\nRUN printf '%s\\n' 'path-include=/usr/share/doc/fzf/examples/' 'path-include=/usr/share/doc/fzf/examples/*'", "findings: 0", 0},
		{"secret value", "ENV TOKEN=" + secret, ":1:11: high entropy", 1},
		{"quoted secret", "RUN printf '%s' 'TOKEN=" + secret + "'", "high entropy", 1},
		{"adjacent secret", "ENV NAME=harmless " + secret, "high entropy", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			name := "Dockerfile.dev"
			idx := &trackingIndex{entries: []git.Entry{{Path: name}}, data: map[string][]byte{name: []byte(tc.content)}}
			var out, errOut bytes.Buffer
			service := Service{Index: idx, Out: &out, Err: &errOut}
			if code := service.Run(); code != tc.code || !strings.Contains(out.String(), tc.want) || errOut.Len() != 0 {
				t.Fatalf("code=%d stdout=%q stderr=%q", code, out.String(), errOut.String())
			}
		})
	}
}
