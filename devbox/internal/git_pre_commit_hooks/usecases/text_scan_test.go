package usecases

import (
	"strings"
	"testing"
)

func TestBinaryReason_Normal(t *testing.T) {
	for _, tc := range []struct {
		path string
		data []byte
		skip bool
	}{
		{"a.png", []byte("text"), true}, {"data", []byte{0, 1}, true},
		{"a.txt", []byte{255}, true}, {"a", []byte("日本語"), false},
		{"a", nil, false}, {"image", []byte("ABC"), false},
	} {
		if got := binaryReason(tc.path, tc.data) != ""; got != tc.skip {
			t.Errorf("%q: %v", tc.path, got)
		}
	}
}

func TestScanHomePaths_Normal(t *testing.T) {
	root := "/ho" + "me/"
	content := root + "user " + root + "user/file " + root + "user2/x " + root + "alice-secret\n" + strings.Repeat("a", 70000) + root + "private"
	got := scanHomePaths(content)
	if len(got) != 3 || got[0].Value != root+"user2/x" || got[1].Value != root+"alice-secret" || got[2].Line != 2 {
		t.Fatalf("unexpected paths: %#v", got)
	}
}
