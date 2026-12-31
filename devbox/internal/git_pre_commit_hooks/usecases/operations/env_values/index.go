package env_values

import (
	"fmt"
	"regexp"
	"strings"
)

type Value struct {
	Line, Column int
	Value        string
}

var envName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// envValues preserves source positions and does not expand or execute values.
func Parse(content string) ([]Value, error) {
	var values []Value
	for i, raw := range strings.Split(content, "\n") {
		line := strings.TrimSuffix(raw, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq < 0 {
			return nil, fmt.Errorf("line %d: expected an assignment", i+1)
		}
		name := strings.TrimSpace(line[:eq])
		if strings.HasPrefix(name, "export ") || strings.HasPrefix(name, "export\t") {
			name = strings.TrimSpace(name[len("export"):])
		}
		if !envName.MatchString(name) {
			return nil, fmt.Errorf("line %d: invalid variable name", i+1)
		}
		value := line[eq+1:]
		trimmedValue := strings.TrimLeft(value, " \t")
		if err := validateValue(trimmedValue); err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		values = append(values, Value{Line: i + 1, Column: eq + 2, Value: value})
	}
	return values, nil
}

func validateValue(value string) error {
	if value == "" || value[0] == '#' {
		return nil
	}
	if value[0] == '\'' || value[0] == '"' {
		quote := value[0]
		for i := 1; i < len(value); i++ {
			if value[i] == '\\' && quote == '"' && i+1 < len(value) {
				i++
				continue
			}
			if value[i] == quote {
				rest := strings.TrimSpace(value[i+1:])
				if rest != "" && !strings.HasPrefix(rest, "#") {
					return fmt.Errorf("unexpected characters after quoted value")
				}
				return nil
			}
		}
		return fmt.Errorf("unterminated quoted value")
	}
	for i := 0; i < len(value); i++ {
		if value[i] == '#' && (i == 0 || value[i-1] == ' ' || value[i-1] == '\t') {
			return nil
		}
		if value[i] == '\'' || value[i] == '"' {
			return fmt.Errorf("unexpected quote in unquoted value")
		}
	}
	return nil
}
