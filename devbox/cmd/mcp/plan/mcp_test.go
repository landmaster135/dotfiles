package plan

import "testing"

func TestPlanServer_RegisterTool(t *testing.T) {
	s := mcpInfra.NewServer("test", "1")
	if err := mcpInfra.AddTool(s, createPlanTool(), handlePlanUpdate); err != nil {
		t.Fatal(err)
	}
}
