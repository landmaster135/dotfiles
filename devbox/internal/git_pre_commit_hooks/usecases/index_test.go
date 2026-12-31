package usecases

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/landmaster135/devbox/internal/git_pre_commit_hooks/infrastructures/git"
)

type fakeIndex struct {
	entries  []git.Entry
	contents map[string][]byte
	fail     bool
}

func (f fakeIndex) Staged() ([]git.Entry, error) {
	if f.fail {
		return nil, errors.New("index failed")
	}
	return f.entries, nil
}
func (f fakeIndex) Read(e git.Entry) ([]byte, error) {
	data, ok := f.contents[e.Path]
	if !ok {
		return nil, errors.New("read failed")
	}
	return data, nil
}

func (f fakeIndex) Size(e git.Entry) (int64, error) {
	data, err := f.Read(e)
	return int64(len(data)), err
}

func TestService_Run_ImageSize(t *testing.T) {
	for _, tc := range []struct {
		name    string
		size    int
		mode    string
		missing bool
		code    int
		want    string
	}{
		{"below.jpg", imageSizeLimit - 1, "100644", false, 0, "COMMIT ALLOWED"},
		{"equal.png", imageSizeLimit, "100644", false, 1, "image size 819200 bytes"},
		{"above.webp", imageSizeLimit + 1, "100755", false, 1, "image size 819201 bytes"},
		{"upper.JPG", imageSizeLimit, "100644", false, 1, "image size 819200 bytes"},
		{"other.jpeg", imageSizeLimit, "100644", false, 0, "COMMIT ALLOWED"},
		{"missing.png", 0, "100644", true, 1, "errors: 1"},
		{"module.png", 0, "160000", true, 0, "submodule"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index := fakeIndex{entries: []git.Entry{{Path: tc.name, Mode: tc.mode}}, contents: map[string][]byte{}}
			if !tc.missing {
				index.contents[tc.name] = make([]byte, tc.size)
			}
			var out, errOut bytes.Buffer
			s := Service{Index: index, Out: &out, Err: &errOut}
			if got := s.Run(); got != tc.code || !strings.Contains(out.String(), tc.want) {
				t.Fatalf("code=%d stdout=%q stderr=%q", got, out.String(), errOut.String())
			}
			if tc.missing && tc.mode != "160000" && !strings.Contains(errOut.String(), "read failed") {
				t.Fatal(errOut.String())
			}
		})
	}
}

func TestService_Run_ImageNamedDockerfile(t *testing.T) {
	secret := randomValue()
	index := fakeIndex{entries: []git.Entry{{Path: "Dockerfile.png", Mode: "100644"}}, contents: map[string][]byte{"Dockerfile.png": []byte("ENV KEY=" + secret)}}
	var out, errOut bytes.Buffer
	s := Service{Index: index, Out: &out, Err: &errOut}
	if got := s.Run(); got != 1 || !strings.Contains(out.String(), "high entropy") || errOut.Len() != 0 {
		t.Fatalf("code=%d stdout=%q stderr=%q", got, out.String(), errOut.String())
	}
}

func TestService_Run_Normal(t *testing.T) {
	secret := randomValue()
	root := "/ho" + "me/"
	index := fakeIndex{entries: []git.Entry{{Path: "a.config.ts"}, {Path: "missing.json"}, {Path: "b.json"}, {Path: "module", Mode: "160000"}}, contents: map[string][]byte{"a.config.ts": []byte(secret + "\n" + root + "private"), "b.json": {0}}}
	var out, errOut bytes.Buffer
	service := Service{Index: index, Out: &out, Err: &errOut}
	if code := service.Run(); code != 1 {
		t.Fatal(code)
	}
	result := out.String()
	if strings.Contains(result, secret) || !strings.Contains(result, secret[:3]+strings.Repeat("*", len(secret)-3)) || !strings.Contains(result, root+"private") {
		t.Fatal(result)
	}
	if !strings.Contains(result, "errors: 1") || !strings.Contains(result, "skipped: 2") || !strings.Contains(result, "COMMIT BLOCKED") || !strings.Contains(errOut.String(), "read failed") {
		t.Fatal(result, errOut.String())
	}
}

func TestService_Run_IndexFailure(t *testing.T) {
	var out, errOut bytes.Buffer
	service := Service{Index: fakeIndex{fail: true}, Out: &out, Err: &errOut}
	if service.Run() != 1 || strings.Contains(out.String(), "COMMIT ALLOWED") {
		t.Fatal(out.String())
	}
}

func TestService_Run_Symlink(t *testing.T) {
	idx := fakeIndex{entries: []git.Entry{{Path: "image.json", Mode: "120000"}, {Path: "package-lock.json", Mode: "120000"}, {Path: "photo.png", Mode: "120000"}, {Path: "config.json"}}, contents: map[string][]byte{"config.json": []byte(randomValue()), "image.json": []byte("/absolute"), "package-lock.json": []byte("/absolute"), "photo.png": []byte("/absolute")}}
	var out, errOut bytes.Buffer
	service := Service{Index: idx, Out: &out, Err: &errOut}
	if service.Run() != 1 || !strings.Contains(out.String(), "Checked: 4, skipped: 0, findings: 4, errors: 0") || !strings.Contains(out.String(), "\"package-lock.json\": absolute symbolic link") || !strings.Contains(out.String(), "Replace absolute symbolic links") || !strings.Contains(out.String(), "Remove secrets") || errOut.Len() != 0 {
		t.Fatal(out.String(), errOut.String())
	}
}

func TestService_Run_SymlinkReadError(t *testing.T) {
	idx := fakeIndex{entries: []git.Entry{{Path: "link", Mode: "120000"}}}
	var out, errOut bytes.Buffer
	service := Service{Index: idx, Out: &out, Err: &errOut}
	if service.Run() != 1 || !strings.Contains(out.String(), "errors: 1") || !strings.Contains(errOut.String(), "read failed") {
		t.Fatal(out.String(), errOut.String())
	}
}

func TestService_Run_MultipleErrors(t *testing.T) {
	idx := fakeIndex{entries: []git.Entry{{Path: "missing1.json"}, {Path: "ok.json"}, {Path: "missing2.json"}}, contents: map[string][]byte{"ok.json": []byte(randomValue())}}
	var out, errOut bytes.Buffer
	service := Service{Index: idx, Out: &out, Err: &errOut, Verbose: true}
	if service.Run() != 1 || !strings.Contains(out.String(), "Checked: 1, skipped: 0, findings: 1, errors: 2") || strings.Count(errOut.String(), "read failed") != 2 || strings.Contains(out.String(), "COMMIT ALLOWED") {
		t.Fatal(out.String(), errOut.String())
	}
	if strings.Contains(out.String(), randomValue()) || strings.Contains(errOut.String(), randomValue()) {
		t.Fatal("secret leaked")
	}
}

func TestService_ResultDisplay(t *testing.T) {
	secret := randomValue()
	home := "/ho" + "me/private"
	for _, tc := range []struct {
		name, content, result, suggestion string
		code                              int
	}{
		{"clean", "clean", "✅ FINAL RESULT: COMMIT ALLOWED", "", 0},
		{"secret", secret, "🚫 FINAL RESULT: COMMIT BLOCKED", "Remove secrets", 1},
		{"home", home, "🚫 FINAL RESULT: COMMIT BLOCKED", "Replace forbidden home paths", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			idx := fakeIndex{entries: []git.Entry{{Path: "a.json"}}, contents: map[string][]byte{"a.json": []byte(tc.content)}}
			var out, errOut bytes.Buffer
			s := Service{Index: idx, Out: &out, Err: &errOut}
			if got := s.Run(); got != tc.code || !strings.Contains(out.String(), "📊 Summary:") || !strings.Contains(out.String(), tc.result) || !strings.Contains(out.String(), tc.suggestion) || errOut.Len() != 0 {
				t.Fatalf("code=%d stdout=%q stderr=%q", got, out.String(), errOut.String())
			}
			if tc.name == "home" && (strings.Contains(out.String(), "Remove secrets") || !strings.Contains(out.String(), "❌ \"a.json\":1:1")) {
				t.Fatal(out.String())
			}
			if tc.name == "secret" && (strings.Contains(out.String(), secret) || !strings.Contains(out.String(), secret[:3]+strings.Repeat("*", len(secret)-3))) {
				t.Fatal(out.String())
			}
		})
	}
}

func TestService_YAMLListAssignments(t *testing.T) {
	secret := randomValue()
	home := "/ho" + "me/private"
	for _, tc := range []struct {
		name, path, content, want string
		code                      int
	}{
		{"timezone", "settings.yml", "  - GENERIC_TIMEZONE=Asia/Tokyo", "findings: 0", 0},
		{"uppercase extension", "settings.YAML", "\t- GENERIC_TIMEZONE=Asia/Tokyo", "findings: 0", 0},
		{"secret value and column", "settings.yaml", "  - KEY=" + secret, ":1:9: high entropy:", 1},
		{"second equals remains", "settings.yml", "- KEY=abc=" + secret, ":1:7: high entropy:", 1},
		{"comment assignment", "settings.yml", "  # - NETDATA_EXTRA_DEB_PACKAGES=lm-sensors", "findings: 0", 0},
		{"comment secret value", "settings.yml", "  # - KEY=" + secret, ":1:11: high entropy:", 1},
		{"other comment unchanged", "settings.yml", "# NETDATA_EXTRA_DEB_PACKAGES=lm-sensors", "high entropy", 1},
		{"comment without equals", "settings.yml", "# - " + secret, ":1:5: high entropy:", 1},
		{"non list unchanged", "settings.yml", "GENERIC_TIMEZONE=Asia/Tokyo", "high entropy", 1},
		{"non yaml unchanged", "settings.json", "- GENERIC_TIMEZONE=Asia/Tokyo", "high entropy", 1},
		{"home path remains checked", "settings.yml", "- KEY=" + home, "forbidden home path: " + home, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			idx := fakeIndex{entries: []git.Entry{{Path: tc.path}}, contents: map[string][]byte{tc.path: []byte(tc.content)}}
			var out, errOut bytes.Buffer
			s := Service{Index: idx, Out: &out, Err: &errOut}
			if code := s.Run(); code != tc.code || !strings.Contains(out.String(), tc.want) || errOut.Len() != 0 {
				t.Fatalf("code=%d stdout=%q stderr=%q", code, out.String(), errOut.String())
			}
		})
	}
}
