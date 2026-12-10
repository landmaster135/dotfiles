package config_filter

import "testing"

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
		if got := BinaryReason(tc.path, tc.data) != ""; got != tc.skip {
			t.Errorf("%q: %v", tc.path, got)
		}
	}
	if got := BinaryReason("a.png", []byte("x")); got != "binary extension" {
		t.Fatal(got)
	}
	if got := BinaryReason("a.txt", []byte{0}); got != "binary content or non-UTF-8" {
		t.Fatal(got)
	}
}
