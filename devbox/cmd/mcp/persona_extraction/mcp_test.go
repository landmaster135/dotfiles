package persona_extraction

import "testing"

func TestPersonaExtractionServer_RegisterTool(t *testing.T) {
	s := mcpInfra.NewServer("test", "1")
	if err := mcpInfra.AddTool(s, createPersonaTool(), handlePersonaExtraction); err != nil {
		t.Fatal(err)
	}
}
