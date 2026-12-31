package home_paths

import (
	"regexp"
	"strings"

	"github.com/landmaster135/devbox/internal/git_pre_commit_hooks/usecases/common"
)

var homePattern = regexp.MustCompile(`/ho` + `me/` + `[^\s"'\x60(){}<>,;]+`)

func Scan(content string) []common.Finding {
	var findings []common.Finding
	for number, line := range strings.Split(content, "\n") {
		for _, span := range homePattern.FindAllStringIndex(line, -1) {
			value := line[span[0]:span[1]]
			allowed := false
			for _, user := range []string{"user", "[username]", "alice"} {
				prefix := "/ho" + "me/" + user
				if value == prefix || strings.HasPrefix(value, prefix+"/") {
					allowed = true
					break
				}
			}
			if !allowed {
				findings = append(findings, common.Finding{Line: number + 1, Column: span[0] + 1, Value: value, Reason: "forbidden home path"})
			}
		}
	}
	return findings
}
