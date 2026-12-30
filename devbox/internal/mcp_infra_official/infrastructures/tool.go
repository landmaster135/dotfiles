package infrastructures

import "github.com/modelcontextprotocol/go-sdk/mcp"

// Property defines a tool input property and its JSON Schema constraints.
type Property struct {
	Name        string
	Type        string
	Description string
	Required    bool
	Enum        []string
	Minimum     *float64
	Pattern     string
	Items       any
}

// NewTool constructs an object input schema from its properties.
func NewTool(name, description string, properties ...Property) *mcp.Tool {
	fields := make(map[string]any, len(properties))
	var required []string
	for _, property := range properties {
		field := map[string]any{"type": property.Type}
		if property.Description != "" {
			field["description"] = property.Description
		}
		if len(property.Enum) > 0 {
			field["enum"] = property.Enum
		}
		if property.Minimum != nil {
			field["minimum"] = *property.Minimum
		}
		if property.Pattern != "" {
			field["pattern"] = property.Pattern
		}
		if property.Items != nil {
			field["items"] = property.Items
		}
		fields[property.Name] = field
		if property.Required {
			required = append(required, property.Name)
		}
	}
	schema := map[string]any{"type": "object", "properties": fields}
	if len(required) > 0 {
		schema["required"] = required
	}
	return &mcp.Tool{Name: name, Description: description, InputSchema: schema}
}
