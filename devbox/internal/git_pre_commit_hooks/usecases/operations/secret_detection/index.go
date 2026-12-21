package secret_detection

import (
	"math"
	"regexp"
	"strings"

	"github.com/landmaster135/devbox/internal/git_pre_commit_hooks/usecases/common"
)

const minSecretLength = 24
const entropyThreshold = 4.1

var candidatePattern = regexp.MustCompile(`[A-Za-z0-9_+/=\-]+`)
var excludedPrefixes = []string{"github.com/", "./", "../", "std::", "crate::", "self::", "super::"}
var knownPatterns = []*regexp.Regexp{
	regexp.MustCompile(`sk-` + `[a-zA-Z0-9]{48}`),
	regexp.MustCompile(`ghp_` + `[a-zA-Z0-9]{36}`),
	regexp.MustCompile(`AIza` + `[0-9A-Za-z_-]{35}`),
	regexp.MustCompile(`AKIA` + `[0-9A-Z]{16}`),
	regexp.MustCompile(`xoxp-` + `[0-9]{12}-[0-9]{12}-[0-9]{12}-[a-zA-Z0-9]{32}`),
}
var dottedPattern = regexp.MustCompile(`ya29` + `\.` + `[a-zA-Z0-9_-]+`)

func entropy(value string) float64 {
	counts := make(map[byte]int)
	for i := 0; i < len(value); i++ {
		counts[value[i]]++
	}
	var result float64
	for _, count := range counts {
		p := float64(count) / float64(len(value))
		result -= p * math.Log2(p)
	}
	return result
}

// excludedRanges are determined before splitting candidate characters.
func excludedRanges(line string) [][2]int {
	var result [][2]int
	for i := 0; i < len(line); i++ {
		for _, prefix := range excludedPrefixes {
			if !strings.HasPrefix(line[i:], prefix) {
				continue
			}
			if i > 0 && (isWord(line[i-1]) || line[i-1] == '.' || line[i-1] == '/') {
				continue
			}
			end := i + len(prefix)
			for end < len(line) && !strings.ContainsRune(" \t\r\n\"'`();,{}[]", rune(line[end])) {
				end++
			}
			result = append(result, [2]int{i, end})
			i = end - 1
			break
		}
	}
	return result
}

func isWord(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_'
}

func Scan(content string) []common.Finding {
	return ScanExcluding(content, nil)
}

func ScanExcluding(content string, additional map[int][][2]int) []common.Finding {
	var findings []common.Finding
	for lineNo, line := range strings.Split(content, "\n") {
		ranges := append(excludedRanges(line), additional[lineNo+1]...)
		var known [][2]int
		for _, span := range dottedPattern.FindAllStringIndex(line, -1) {
			if span[1]-span[0] < minSecretLength || overlaps(span, ranges) {
				continue
			}
			known = append(known, [2]int{span[0], span[1]})
			findings = append(findings, common.Finding{Line: lineNo + 1, Column: span[0] + 1, Value: line[span[0]:span[1]], Reason: "known secret pattern"})
		}
		for _, span := range candidatePattern.FindAllStringIndex(line, -1) {
			if overlaps(span, ranges) || overlaps(span, known) {
				continue
			}
			value := line[span[0]:span[1]]
			if len(value) < minSecretLength {
				continue
			}
			reason := ""
			for _, pattern := range knownPatterns {
				if pattern.MatchString(value) {
					reason = "known secret pattern"
					break
				}
			}
			if reason == "" && strings.HasPrefix(value, "/home/user/") {
				offset := len("/home/user/")
				for part := range strings.SplitSeq(value[offset:], "/") {
					if len(part) >= minSecretLength && isHighEntropy(entropy(part)) {
						findings = append(findings, common.Finding{Line: lineNo + 1, Column: span[0] + offset + 1, Value: part, Reason: "high entropy"})
					}
					offset += len(part) + 1
				}
				continue
			}
			if reason == "" && isHighEntropy(entropy(value)) {
				reason = "high entropy"
			}
			if reason != "" {
				findings = append(findings, common.Finding{Line: lineNo + 1, Column: span[0] + 1, Value: value, Reason: reason})
			}
		}
	}
	return findings
}

func isHighEntropy(value float64) bool { return value >= entropyThreshold }

func overlaps(span []int, ranges [][2]int) bool {
	for _, r := range ranges {
		if span[0] < r[1] && span[1] > r[0] {
			return true
		}
	}
	return false
}
