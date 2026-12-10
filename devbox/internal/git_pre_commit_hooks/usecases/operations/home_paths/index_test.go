package home_paths

import (
	"strings"
	"testing"
)

func TestScanHomePaths_Lines(t *testing.T) {
	root := "/ho" + "me/"
	for _, suffix := range []string{"", "\n", "\r\n"} {
		got := Scan("ok\r\nx " + root + "private" + suffix)
		if len(got) != 1 || got[0].Line != 2 || got[0].Column != 3 || got[0].Value != root+"private" {
			t.Fatalf("%#v", got)
		}
	}
}

func TestScanHomePaths_Normal(t *testing.T) {
	root := "/ho" + "me/"
	content := root + "user " + root + "user/file " + root + "user2/x " + root + "alice-secret\n" + strings.Repeat("a", 70000) + root + "private"
	got := Scan(content)
	if len(got) != 3 || got[0].Value != root+"user2/x" || got[1].Value != root+"alice-secret" || got[2].Line != 2 {
		t.Fatalf("unexpected paths: %#v", got)
	}
}
