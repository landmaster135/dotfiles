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

func TestService_Run_Normal(t *testing.T) {
	secret := randomValue()
	root := "/ho" + "me/"
	index := fakeIndex{entries: []git.Entry{{Path: "a.ts"}, {Path: "missing"}, {Path: "b.png"}, {Path: "module", Mode: "160000"}}, contents: map[string][]byte{"a.ts": []byte(secret + "\n" + root + "private"), "b.png": []byte("x")}}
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
	path := "/ho" + "me/private"
	idx := fakeIndex{entries: []git.Entry{{Path: "image.png", Mode: "120000"}}, contents: map[string][]byte{"image.png": []byte(path)}}
	var out, errOut bytes.Buffer
	service := Service{Index: idx, Out: &out, Err: &errOut}
	if service.Run() != 1 || !strings.Contains(out.String(), path) {
		t.Fatal(out.String())
	}
}

func TestService_Run_MultipleErrors(t *testing.T) {
	idx := fakeIndex{entries: []git.Entry{{Path: "missing1"}, {Path: "ok"}, {Path: "missing2"}}, contents: map[string][]byte{"ok": []byte(randomValue())}}
	var out, errOut bytes.Buffer
	service := Service{Index: idx, Out: &out, Err: &errOut, Verbose: true}
	if service.Run() != 1 || !strings.Contains(out.String(), "Checked: 1, skipped: 0, findings: 1, errors: 2") || strings.Count(errOut.String(), "read failed") != 2 || strings.Contains(out.String(), "COMMIT ALLOWED") {
		t.Fatal(out.String(), errOut.String())
	}
	if strings.Contains(out.String(), randomValue()) || strings.Contains(errOut.String(), randomValue()) {
		t.Fatal("secret leaked")
	}
}
