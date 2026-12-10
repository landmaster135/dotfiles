package secret_detection

import (
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

var imageDigest = regexp.MustCompile(`(?i)@sha256:[a-f0-9]{64}$`)
var fromDigest = regexp.MustCompile(`(?i)^\s*from\s+(?:--platform=\S+\s+)?([^\s@]+)(@sha256:[a-f0-9]{64})(?:\s|$|#)`)
var imageName = regexp.MustCompile(`^[A-Za-z0-9_$][A-Za-z0-9_./:$\-{}]*$`)

// imageDigestRanges returns byte ranges in original lines for image references only.
func ImageDigestRanges(path, content string) (map[int][][2]int, error) {
	name := filepath.Base(path)
	ranges := make(map[int][][2]int)
	lines := strings.Split(content, "\n")
	if name == "Dockerfile" || name == "Containerfile" {
		for i, line := range lines {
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
	decoder := yaml.NewDecoder(strings.NewReader(content))
	for {
		var doc yaml.Node
		if err := decoder.Decode(&doc); err != nil {
			if err == io.EOF {
				break
			}
			return nil, fmt.Errorf("invalid Compose YAML")
		}
		if err := collectImageRanges(&doc, lines, ranges); err != nil {
			return nil, err
		}
	}
	return ranges, nil
}

func collectImageRanges(doc *yaml.Node, lines []string, ranges map[int][][2]int) error {
	if len(doc.Content) == 0 {
		return nil
	}
	root := doc.Content[0]
	if hasMerge(root) {
		return fmt.Errorf("line %d: unsupported Compose mapping merge", root.Line)
	}
	services := mappingValue(root, "services")
	if services != nil && services.Kind == yaml.AliasNode {
		return fmt.Errorf("line %d: unsupported Compose services alias", services.Line)
	}
	if services == nil || services.Kind != yaml.MappingNode {
		return nil
	}
	if hasMerge(services) {
		return fmt.Errorf("line %d: unsupported Compose services merge", services.Line)
	}
	for i := 1; i < len(services.Content); i += 2 {
		service := services.Content[i]
		if service.Kind == yaml.AliasNode || hasMerge(service) {
			return fmt.Errorf("line %d: unsupported Compose service alias or merge", service.Line)
		}
		image := mappingValue(service, "image")
		if image == nil {
			continue
		}
		if image.Kind != yaml.ScalarNode || image.Style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0 || image.Line < 1 || image.Line > len(lines) {
			return fmt.Errorf("line %d: unsupported Compose image value", image.Line)
		}
		line := lines[image.Line-1]
		start, ok := byteColumn(line, image.Column)
		if !ok || start >= len(line) {
			return fmt.Errorf("line %d: unsupported Compose image value", image.Line)
		}
		if line[start] == '\'' || line[start] == '"' {
			start++
		}
		if !strings.HasPrefix(line[start:], image.Value) {
			return fmt.Errorf("line %d: unsupported Compose image value; use a single-line image without escapes", image.Line)
		}
		matched := imageDigest.FindString(image.Value)
		if matched == "" || !imageName.MatchString(strings.TrimSuffix(image.Value, matched)) {
			continue
		}
		pos := start + len(image.Value) - len(matched)
		ranges[image.Line] = append(ranges[image.Line], [2]int{pos, pos + len(matched)})
	}
	return nil
}

func hasMerge(node *yaml.Node) bool {
	if node == nil || node.Kind != yaml.MappingNode {
		return false
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Tag == "!!merge" {
			return true
		}
	}
	return false
}

func byteColumn(line string, column int) (int, bool) {
	if column < 1 {
		return 0, false
	}
	for pos := range line {
		if column == 1 {
			return pos, true
		}
		column--
	}
	return len(line), column == 1
}

func mappingValue(node *yaml.Node, key string) *yaml.Node {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}
	return nil
}
