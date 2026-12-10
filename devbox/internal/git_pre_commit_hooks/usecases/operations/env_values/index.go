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
		if len(trimmedValue) > 0 && (trimmedValue[0] == '\'' || trimmedValue[0] == '"') && !closedEnvQuote(trimmedValue) {
			return nil, fmt.Errorf("line %d: unterminated quoted value", i+1)
		}
		values = append(values, Value{Line: i + 1, Column: eq + 2, Value: value})
	}
	return values, nil
}

func closedEnvQuote(value string) bool {
	quote := value[0]
	for i := 1; i < len(value); i++ {
		if value[i] == '\\' && quote == '"' && i+1 < len(value) {
			i++
			continue
		}
		if value[i] == quote {
			return true
		}
	}
	return false
}
