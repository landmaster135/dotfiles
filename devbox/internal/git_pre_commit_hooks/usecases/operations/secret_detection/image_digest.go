package secret_detection

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/landmaster135/devbox/internal/git_pre_commit_hooks/usecases/operations/config_filter"
)

var imageDigest = regexp.MustCompile(`(?i)@sha256:[a-f0-9]{64}$`)
var fromDigest = regexp.MustCompile(`(?i)^\s*from\s+(?:--platform=\S+\s+)?([^\s@]+)(@sha256:[a-f0-9]{64})(?:\s|$)`)
var fromInstruction = regexp.MustCompile(`(?i)^\s*from(?:\s|$)`)
var dockerEscape = regexp.MustCompile("(?i)^\\s*#\\s*escape\\s*=\\s*([\\\\`])\\s*$")
var imageName = regexp.MustCompile(`^[A-Za-z0-9_$][A-Za-z0-9_./:$\-{}]*$`)

// ImageDigestRanges finds image digests without parsing or executing configuration.
func ImageDigestRanges(path, content string) (map[int][][2]int, error) {
	name := filepath.Base(path)
	ranges := make(map[int][][2]int)
	lines := strings.Split(content, "\n")
	if config_filter.IsDockerfile(path) || name == "Containerfile" {
		escape := byte('\\')
		continued, instructionsStarted := false, false
		for i, line := range lines {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				if !instructionsStarted {
					if directive := dockerEscape.FindStringSubmatch(line); directive != nil {
						escape = directive[1][0]
					}
				}
				continue
			}
			instructionsStarted = true
			isFrom := !continued && fromInstruction.MatchString(line)
			continued = strings.HasSuffix(trimmed, string(escape))
			if isFrom && continued {
				return nil, fmt.Errorf("line %d: unsupported multiline Docker FROM; use a single-line instruction", i+1)
			}
			if !isFrom {
				continue
			}
			m := fromDigest.FindStringSubmatchIndex(line)
			if m != nil && imageName.MatchString(line[m[2]:m[3]]) {
				ranges[i+1] = append(ranges[i+1], [2]int{m[4], m[5]})
			}
		}
		return ranges, nil
	}
	lower := strings.ToLower(name)
	if !(lower == "compose.yaml" || lower == "compose.yml" || lower == "docker-compose.yaml" || lower == "docker-compose.yml" || ((strings.HasPrefix(lower, "compose.") || strings.HasPrefix(lower, "docker-compose.")) && (strings.HasSuffix(lower, ".yaml") || strings.HasSuffix(lower, ".yml")))) {
		return ranges, nil
	}
	return composeRanges(lines)
}

// composeRanges recognizes direct service image lines and single-line flow mappings.
// It never evaluates YAML or removes text outside a recognized image value.
func composeRanges(lines []string) (map[int][][2]int, error) {
	ranges := make(map[int][][2]int)
	servicesIndent, serviceIndent, fieldIndent := -1, -1, -1
	imageIndent, imageLine := -1, 0
	seenServices, seenImage := false, false
	servicesSeen := make(map[string]bool)
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " \t"))
		if imageIndent >= 0 {
			if indent > imageIndent {
				return nil, fmt.Errorf("line %d: unsupported Compose image value; use a single-line image without escapes", imageLine)
			}
			imageIndent = -1
		}
		key, valueStart, ok := lineKey(line, indent)
		if !ok {
			continue
		}
		if key == "services" && indent == 0 {
			if seenServices {
				return nil, fmt.Errorf("line %d: duplicate Compose services", i+1)
			}
			seenServices = true
			servicesIndent, serviceIndent, fieldIndent = indent, -1, -1
			value := strings.TrimSpace(line[valueStart:])
			if strings.HasPrefix(value, "*") || strings.HasPrefix(value, "&") || strings.HasPrefix(value, "<<:") {
				return nil, fmt.Errorf("line %d: unsupported Compose services alias", i+1)
			}
			if strings.HasPrefix(value, "{") {
				flow, err := flowImageRanges(line, valueStart, 2, i+1)
				if err != nil {
					return nil, err
				}
				ranges[i+1] = append(ranges[i+1], flow...)
				servicesIndent = -1
			} else if value != "" && !strings.HasPrefix(value, "#") {
				servicesIndent = -1
			}
			continue
		}
		if key == "<<" && (indent == 0 || servicesIndent >= 0 && (serviceIndent < 0 || fieldIndent < 0 || indent <= fieldIndent)) {
			return nil, fmt.Errorf("line %d: unsupported Compose merge", i+1)
		}
		if servicesIndent < 0 {
			continue
		}
		if indent <= servicesIndent {
			servicesIndent, serviceIndent, fieldIndent = -1, -1, -1
			continue
		}
		if serviceIndent < 0 || indent == serviceIndent {
			serviceIndent, fieldIndent = indent, -1
			seenImage = false
			if servicesSeen[key] {
				return nil, fmt.Errorf("line %d: duplicate Compose service", i+1)
			}
			servicesSeen[key] = true
			value := strings.TrimSpace(line[valueStart:])
			if strings.HasPrefix(value, "*") || strings.HasPrefix(value, "&") {
				return nil, fmt.Errorf("line %d: unsupported Compose service alias", i+1)
			}
			if strings.HasPrefix(value, "{") {
				flow, err := flowImageRanges(line, valueStart, 1, i+1)
				if err != nil {
					return nil, err
				}
				ranges[i+1] = append(ranges[i+1], flow...)
			}
			continue
		}
		if indent < serviceIndent {
			serviceIndent, fieldIndent = -1, -1
			continue
		}
		if fieldIndent < 0 || indent < fieldIndent {
			fieldIndent = indent
		}
		if indent != fieldIndent || key != "image" {
			continue
		}
		if seenImage {
			return nil, fmt.Errorf("line %d: duplicate Compose image", i+1)
		}
		seenImage = true
		span, err := imageValueRange(line, valueStart, i+1)
		if err != nil {
			return nil, err
		}
		imageIndent, imageLine = indent, i+1
		if span[1] > span[0] {
			ranges[i+1] = append(ranges[i+1], span)
		}
	}
	return ranges, nil
}

func lineKey(line string, start int) (string, int, bool) {
	if start >= len(line) {
		return "", 0, false
	}
	pos := strings.IndexByte(line[start:], ':')
	if pos < 0 {
		return "", 0, false
	}
	pos += start
	key := strings.TrimSpace(line[start:pos])
	if key == "" || strings.ContainsAny(key, "{}[],") {
		return "", 0, false
	}
	if len(key) >= 2 && ((key[0] == '\'' && key[len(key)-1] == '\'') || (key[0] == '"' && key[len(key)-1] == '"')) {
		key = key[1 : len(key)-1]
	}
	return key, pos + 1, true
}

// imageValueRange accepts a single-line value and returns only its digest span.
func imageValueRange(line string, start, number int) ([2]int, error) {
	for start < len(line) && (line[start] == ' ' || line[start] == '\t') {
		start++
	}
	bad := func() ([2]int, error) {
		return [2]int{}, fmt.Errorf("line %d: unsupported Compose image value; use a single-line image without escapes", number)
	}
	if start >= len(line) || strings.ContainsRune("#>|*&[", rune(line[start])) {
		return bad()
	}
	end := start
	if line[start] == '\'' || line[start] == '"' {
		quote := line[start]
		start++
		end = start
		for end < len(line) && line[end] != quote {
			if line[end] == '\\' {
				return bad()
			}
			end++
		}
		if end == len(line) {
			return bad()
		}
		if end+1 < len(line) && line[end+1] == quote {
			return bad()
		}
	} else {
		for end < len(line) && !strings.ContainsRune(" \t\r,}#", rune(line[end])) {
			if line[end] == '\\' || line[end] == '\'' || line[end] == '"' {
				return bad()
			}
			end++
		}
		if end == start {
			return bad()
		}
		if end < len(line) && line[end] == '#' {
			return [2]int{}, nil
		}
	}
	value := line[start:end]
	matched := imageDigest.FindString(value)
	if matched == "" || !imageName.MatchString(strings.TrimSuffix(value, matched)) {
		return [2]int{}, nil
	}
	pos := end - len(matched)
	return [2]int{pos, end}, nil
}

// flowImageRanges tracks braces only on the current line; quoted text and comments are not examined as keys.
func flowImageRanges(line string, start, imageDepth, number int) ([][2]int, error) {
	var ranges [][2]int
	depth := 0
	seenImage := false
	for i := start; i < len(line); i++ {
		switch line[i] {
		case '\'', '"':
			quote := line[i]
			keyStart := i
			i++
			for i < len(line) && line[i] != quote {
				if line[i] == '\\' && quote == '"' && i+1 < len(line) {
					i++
				}
				i++
			}
			if depth == imageDepth && i < len(line) && line[keyStart+1:i] == "image" && i+1 < len(line) && line[i+1] == ':' && (keyStart == 0 || strings.ContainsRune(" \t,{", rune(line[keyStart-1]))) {
				if seenImage {
					return nil, fmt.Errorf("line %d: duplicate Compose image", number)
				}
				seenImage = true
				span, err := imageValueRange(line, i+2, number)
				if err != nil {
					return nil, err
				}
				if span[1] > span[0] {
					ranges = append(ranges, span)
				}
			}
		case '#':
			if i == 0 || line[i-1] == ' ' || line[i-1] == '\t' {
				return nil, fmt.Errorf("line %d: unsupported multiline Compose flow mapping", number)
			}
		case '{':
			depth++
		case '}':
			if depth == imageDepth {
				seenImage = false
			}
			depth--
			if depth <= 0 {
				return ranges, nil
			}
		case '*':
			if i == 0 || strings.ContainsRune(" \t:,", rune(line[i-1])) {
				return nil, fmt.Errorf("line %d: unsupported Compose service alias", number)
			}
		case '<':
			if strings.HasPrefix(line[i:], "<<:") {
				return nil, fmt.Errorf("line %d: unsupported Compose service merge", number)
			}
		default:
			if depth == imageDepth && strings.HasPrefix(line[i:], "image:") && (i == 0 || strings.ContainsRune(" \t,{", rune(line[i-1]))) {
				if seenImage {
					return nil, fmt.Errorf("line %d: duplicate Compose image", number)
				}
				seenImage = true
				span, err := imageValueRange(line, i+len("image:"), number)
				if err != nil {
					return nil, err
				}
				if span[1] > span[0] {
					ranges = append(ranges, span)
				}
			}
		}
	}
	return nil, fmt.Errorf("line %d: unsupported multiline Compose flow mapping", number)
}
