package env_values

import (
	"strings"
	"testing"

	"github.com/landmaster135/devbox/internal/git_pre_commit_hooks/usecases/common"
	"github.com/landmaster135/devbox/internal/git_pre_commit_hooks/usecases/operations/home_paths"
	"github.com/landmaster135/devbox/internal/git_pre_commit_hooks/usecases/operations/secret_detection"
)

func randomValue() string { return "4Th6Gio8" + "l2fn7F4G" + "bBw7myH2eF" }

func TestEnvValues(t *testing.T) {
	secret := randomValue()
	root := "/ho" + "me/"
	content := "# comment\r\nCODEX_BIN=/absolute/path/to/codex\r\n" + "CODEX_WORKSPACE=" + root + "user/arrgent\n" + "CODEX_HOME_HOST=${HOME}/.codex\n" + "  export KEY = '" + secret + "==value' # comment\nEMPTY=\n"
	values, err := Parse(content)
	if err != nil || len(values) != 5 {
		t.Fatalf("%#v %v", values, err)
	}
	var found []common.Finding
	for _, v := range values {
		for _, f := range secret_detection.Scan(v.Value) {
			f.Line = v.Line
			f.Column += v.Column - 1
			found = append(found, f)
		}
		if got := home_paths.Scan(v.Value); len(got) != 0 {
			t.Fatalf("unexpected path %#v", got)
		}
	}
	if len(found) != 1 || found[0].Line != 5 || found[0].Column != 17 || !strings.Contains(found[0].Value, secret) {
		t.Fatalf("%#v", found)
	}
	values, err = Parse("KEY=\"x\\\"y\"\nNEXT='ok'\nPATH=abc#literal\nCOMMENT=abc # unmatched \" here")
	if err != nil || len(values) != 4 {
		t.Fatalf("%#v %v", values, err)
	}
}

func TestEnvValues_Errors(t *testing.T) {
	for _, input := range []string{"missing", "=value", "1BAD=value", "VALUE='unfinished", "VALUE=\"unfinished", "VALUE=prefix\"unfinished", "VALUE=prefix'suffix'", "VALUE=\"ok\"suffix", "VALUE='ok'\"oops", "ok=x\nBAD"} {
		if _, err := Parse(input); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
	value := "QWERTYUI" + "ASDFGHJK" + "ZXCVBN12"
	values, err := Parse(value + "=safe")
	if err != nil || len(secret_detection.Scan(values[0].Value)) != 0 {
		t.Fatalf("%v", err)
	}
}
