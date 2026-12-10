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
		{"utf16", []byte{255, 254, 65, 0}, true},
		{"a", nil, false}, {"image", []byte("ABC"), false},
		{"note.unknown", []byte("日本語"), false}, {"image.unknown", []byte{1, 2, 3}, false},
	} {
		if got := binaryReason(tc.path, tc.data) != ""; got != tc.skip {
			t.Errorf("%q: %v", tc.path, got)
		}
	}
}

func TestScanHomePaths_Lines(t *testing.T) {
	root := "/ho" + "me/"
	for _, suffix := range []string{"", "\n", "\r\n"} {
		got := scanHomePaths("ok\r\nx " + root + "private" + suffix)
		if len(got) != 1 || got[0].Line != 2 || got[0].Column != 3 || got[0].Value != root+"private" {
			t.Fatalf("%#v", got)
		}
	}
	if got := binaryReason("a.png", []byte("x")); got != "binary extension" {
		t.Fatal(got)
	}
	if got := binaryReason("a.txt", []byte{0}); got != "binary content or non-UTF-8" {
		t.Fatal(got)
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
