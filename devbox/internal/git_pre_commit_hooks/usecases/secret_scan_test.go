package usecases

import (
	"strings"
	"testing"
)

func randomValue() string { return "4Th6Gio8" + "l2fn7F4G" + "bBw7myH2eF" }

func TestScanSecrets_Normal(t *testing.T) {
	value := randomValue()
	if len(value) < minSecretLength || entropy(value) < entropyThreshold {
		t.Fatal("bad test value")
	}
	for _, input := range []string{
		"const key = '" + value + "';", "api_key: " + value,
		"// test dummy " + value, "{\"mcpServers\":{\"env\":\"" + value + "\"}}",
	} {
		f := scanSecrets(input)
		if len(f) != 1 || f[0].Value != value {
			t.Errorf("unexpected findings: %#v", f)
		}
	}
}

func TestScanSecrets_Boundaries(t *testing.T) {
	value := randomValue()
	for _, tc := range []struct {
		input string
		want  int
	}{
		{value[:23], 0}, {value[:24], 1}, {value[:25], 1},
		{strings.Repeat("A", 48), 0}, {"", 0},
		{"sk-" + strings.Repeat("A", 48), 1},
		{"sk-" + strings.Repeat("A", 20), 0},
		{"ya29" + "." + strings.Repeat("A", 20), 1},
		{"ya29" + "." + strings.Repeat("A", 18), 0},
	} {
		if got := len(scanSecrets(tc.input)); got != tc.want {
			t.Errorf("length %d: got %d want %d", len(tc.input), got, tc.want)
		}
	}
	if entropy(strings.Repeat("A", 24)) != 0 || entropy(value) < 4.1 {
		t.Fatal("entropy mismatch")
	}
	below := strings.Repeat("abcdefgh", 3)
	if entropy(below) >= entropyThreshold || len(scanSecrets(below)) != 0 {
		t.Fatal("below threshold")
	}
	if entropy(value[:24]) < entropyThreshold || len(scanSecrets(value[:24])) != 1 {
		t.Fatal("above threshold")
	}
}

func TestScanSecrets_Prefixes(t *testing.T) {
	value := randomValue()
	for _, prefix := range excludedPrefixes {
		line := "import \"" + prefix + value + "\"; const key = '" + value + "'"
		got := scanSecrets(line)
		if len(got) != 1 || got[0].Value != value {
			t.Errorf("%q: got %#v", prefix, got)
		}
	}
	if got := scanSecrets("xxgithub.com/" + value); len(got) == 0 {
		t.Fatal("similar prefix skipped")
	}
}
