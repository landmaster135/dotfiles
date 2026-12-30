// Package pull_request_body prepares pull request descriptions for publication.
package pull_request_body

import "strings"

// Format removes HTML comments and fills empty ATX heading sections with none.
// Fenced and indented code blocks and inline code are kept as written.
func Format(body string) string {
	if body == "" {
		return body
	}
	crlf := strings.Contains(body, "\r\n") && strings.Count(body, "\r\n") == strings.Count(body, "\n")
	if crlf {
		body = strings.ReplaceAll(body, "\r\n", "\n")
	}
	lines := strings.Split(body, "\n")
	cleaned := make([]string, 0, len(lines))
	var fence byte
	var fenceLen int
	inComment := false
	for i, line := range lines {
		trimmed := strings.TrimLeft(line, " ")
		indent := len(line) - len(trimmed)
		if fence != 0 {
			cleaned = append(cleaned, line)
			if indent <= 3 && countPrefix(trimmed, fence) >= fenceLen && strings.TrimSpace(trimmed[countPrefix(trimmed, fence):]) == "" {
				fence = 0
			}
			continue
		}
		if !inComment && indent <= 3 && len(trimmed) > 0 && (trimmed[0] == '`' || trimmed[0] == '~') {
			n := countPrefix(trimmed, trimmed[0])
			if n >= 3 && (trimmed[0] != '`' || !strings.Contains(trimmed[n:], "`")) {
				fence, fenceLen = trimmed[0], n
				cleaned = append(cleaned, line)
				continue
			}
		}
		if !inComment && (indent >= 4 || strings.HasPrefix(line, "\t")) {
			cleaned = append(cleaned, line)
			continue
		}
		var out strings.Builder
		hadComment := false
		for pos := 0; pos < len(line); {
			if inComment {
				hadComment = true
				end := strings.Index(line[pos:], "-->")
				if end < 0 {
					pos = len(line)
					continue
				}
				pos += end + 3
				inComment = false
				continue
			}
			if line[pos] == '`' {
				n := countPrefix(line[pos:], '`')
				delim := strings.Repeat("`", n)
				end := strings.Index(line[pos+n:], delim)
				if end >= 0 {
					end += pos + 2*n
					out.WriteString(line[pos:end])
					pos = end
					continue
				}
			}
			if strings.HasPrefix(line[pos:], "<!--") {
				// An unclosed marker is left untouched rather than discarding content.
				if !strings.Contains(line[pos+4:], "-->") && !strings.Contains(strings.Join(lines[i+1:], "\n"), "-->") {
					out.WriteString(line[pos:])
					break
				}
				inComment, hadComment = true, true
				pos += 4
				continue
			}
			out.WriteByte(line[pos])
			pos++
		}
		if hadComment && strings.TrimSpace(out.String()) == "" {
			continue
		}
		cleaned = append(cleaned, out.String())
	}

	result := make([]string, 0, len(cleaned))
	section := -1
	hasContent := false
	fence = 0
	for _, line := range cleaned {
		trimmed := strings.TrimLeft(line, " ")
		indent := len(line) - len(trimmed)
		if fence != 0 {
			result = append(result, line)
			hasContent = true
			if indent <= 3 && countPrefix(trimmed, fence) >= fenceLen && strings.TrimSpace(trimmed[countPrefix(trimmed, fence):]) == "" {
				fence = 0
			}
			continue
		}
		if indent <= 3 && len(trimmed) > 0 && (trimmed[0] == '`' || trimmed[0] == '~') {
			n := countPrefix(trimmed, trimmed[0])
			if n >= 3 && (trimmed[0] != '`' || !strings.Contains(trimmed[n:], "`")) {
				fence, fenceLen = trimmed[0], n
			}
		}
		if fence == 0 && isHeading(line) {
			if section >= 0 && !hasContent {
				result = append(result[:section+1], append([]string{"none."}, result[section+1:]...)...)
			}
			result = append(result, line)
			section = len(result) - 1
			hasContent = false
			continue
		}
		result = append(result, line)
		if strings.TrimSpace(line) != "" {
			hasContent = true
		}
	}
	if section >= 0 && !hasContent {
		result = append(result[:section+1], append([]string{"none."}, result[section+1:]...)...)
	}
	formatted := strings.Join(result, "\n")
	if crlf {
		formatted = strings.ReplaceAll(formatted, "\n", "\r\n")
	}
	return formatted
}

func countPrefix(s string, c byte) int {
	i := 0
	for i < len(s) && s[i] == c {
		i++
	}
	return i
}

func isHeading(line string) bool {
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) > 3 {
		return false
	}
	n := countPrefix(trimmed, '#')
	return n >= 1 && n <= 6 && (n == len(trimmed) || trimmed[n] == ' ' || trimmed[n] == '\t')
}
