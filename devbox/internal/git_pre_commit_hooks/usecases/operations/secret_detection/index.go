package secret_detection

import (
	"encoding/json"
	"math"
	"regexp"
	"strings"

	"github.com/landmaster135/devbox/internal/git_pre_commit_hooks/usecases/common"
)

const minSecretLength = 24
const entropyThreshold = 4.1

var candidatePattern = regexp.MustCompile(`[A-Za-z0-9_+/=\-]+`)
var urlPattern = regexp.MustCompile(`https?://[^\s"'\x60\\<>{}\[\]()]+`)
var filenamePattern = regexp.MustCompile(`[\pL\pN_+\-.]+`)
var allowedFilenameExtensions = []string{".safetensors"}
var excludedPrefixes = []string{"github.com/", "./", "../", "std::", "crate::", "self::", "super::"}
var knownPatterns = []*regexp.Regexp{
	regexp.MustCompile(`sk-` + `[a-zA-Z0-9]{48}`),
	regexp.MustCompile(`ghp_` + `[a-zA-Z0-9]{36}`),
	regexp.MustCompile(`AIza` + `[0-9A-Za-z_-]{35}`),
	regexp.MustCompile(`AKIA` + `[0-9A-Z]{16}`),
	regexp.MustCompile(`xoxp-` + `[0-9]{12}-[0-9]{12}-[0-9]{12}-[a-zA-Z0-9]{32}`),
}
var dottedPattern = regexp.MustCompile(`ya29` + `\.` + `[a-zA-Z0-9_-]+`)
var jsonStringPattern = regexp.MustCompile(`"(?:\\.|[^"\\])*"`)
var jsonPathPattern = regexp.MustCompile(`(?:\$HOME|\$\{HOME\}|~|\.\.?)/[^\s"'\\=]*|/[^\s"'\\=]*`)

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
	return scan(content, additional, nil)
}

// ScanJSONExcluding recognizes paths in JSON string values while preserving source positions.
func ScanJSONExcluding(content string, additional map[int][][2]int) []common.Finding {
	return scan(content, additional, jsonPathRanges(content))
}

func jsonPathRanges(content string) map[int][][2]int {
	if !json.Valid([]byte(content)) {
		return nil
	}
	result := make(map[int][][2]int)
	lineStart := 0
	for lineNo, line := range strings.Split(content, "\n") {
		for _, token := range jsonStringPattern.FindAllStringIndex(line, -1) {
			if strings.HasPrefix(strings.TrimLeft(content[lineStart+token[1]:], " \t\r\n"), ":") {
				continue // Object key.
			}
			value := line[token[0]+1 : token[1]-1]
			for _, span := range jsonPathPattern.FindAllStringIndex(value, -1) {
				start := token[0] + 1 + span[0]
				if span[0] > 0 && !strings.ContainsRune(" \t=([{", rune(value[span[0]-1])) {
					continue
				}
				result[lineNo+1] = append(result[lineNo+1], [2]int{start, token[0] + 1 + span[1]})
			}
		}
		lineStart += len(line) + 1
	}
	return result
}

func scan(content string, additional, paths map[int][][2]int) []common.Finding {
	var findings []common.Finding
	for lineNo, line := range strings.Split(content, "\n") {
		var ranges [][2]int
		for _, r := range excludedRanges(line) {
			if !overlaps(r[:], paths[lineNo+1]) {
				ranges = append(ranges, r)
			}
		}
		ranges = append(ranges, additional[lineNo+1]...)
		filenames := allowedFilenameRanges(line)
		urls := urlPattern.FindAllStringIndex(line, -1)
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
			if reason == "" && (strings.HasPrefix(value, "/") || overlaps(span, paths[lineNo+1])) {
				offset := 0
				for part := range strings.SplitSeq(value[offset:], "/") {
					findings = append(findings, entropyFindings(part, lineNo+1, span[0]+offset, filenames)...)
					offset += len(part) + 1
				}
				continue
			}
			if reason != "" {
				findings = append(findings, common.Finding{Line: lineNo + 1, Column: span[0] + 1, Value: value, Reason: reason})
			} else {
				findings = append(findings, entropyURLParts(value, lineNo+1, span[0], filenames, urls)...)
			}
		}
	}
	return findings
}

// entropyURLParts separates URL path and query components while retaining byte positions.
func entropyURLParts(value string, line, start int, filenames [][2]int, urls [][]int) []common.Finding {
	var findings []common.Finding
	part := 0
	for i := 0; i < len(value); i++ {
		pos := start + i
		inURL := false
		for _, url := range urls {
			if pos >= url[0] && pos < url[1] {
				inURL = true
				break
			}
		}
		if inURL && (value[i] == '/' || value[i] == '=') {
			findings = append(findings, entropyFindings(value[part:i], line, start+part, filenames)...)
			part = i + 1
		}
	}
	return append(findings, entropyFindings(value[part:], line, start+part, filenames)...)
}

// allowedFilenameRanges identifies complete filenames before candidates are split at dots.
func allowedFilenameRanges(line string) [][2]int {
	var ranges [][2]int
	for _, span := range filenamePattern.FindAllStringIndex(line, -1) {
		name := line[span[0]:span[1]]
		for _, ext := range allowedFilenameExtensions {
			if len(name) > len(ext) && strings.HasSuffix(strings.ToLower(name), ext) {
				ranges = append(ranges, [2]int{span[0], span[1]})
				break
			}
		}
	}
	return ranges
}

func entropyFindings(value string, line, start int, filenames [][2]int) []common.Finding {
	var findings []common.Finding
	end := start + len(value)
	check := func(from, to int) {
		if to-from < minSecretLength {
			return
		}
		part := value[from-start : to-start]
		if isHighEntropy(entropy(part)) {
			findings = append(findings, common.Finding{Line: line, Column: from + 1, Value: part, Reason: "high entropy"})
		}
	}
	pos := start
	for _, r := range filenames {
		if r[1] <= pos || r[0] >= end {
			continue
		}
		if r[0] > pos {
			check(pos, r[0])
		}
		pos = min(r[1], end)
	}
	check(pos, end)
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
