package mila

import "testing"

func TestManagedAgentDetachedAssociations(t *testing.T) {
	d := ManagedAgentDraft{Role: "original-id", Skills: []string{"skill-id"}, MCP: []string{"mcp-id"}, Targets: []string{"machine-family-id"}}
	sent := d.Clone()
	d.Skills[0] = "other"
	d.MCP[0] = "other"
	d.Targets[0] = "other"
	if sent.Skills[0] != "skill-id" || sent.MCP[0] != "mcp-id" || sent.Targets[0] != "machine-family-id" || sent.Role != "original-id" {
		t.Fatal("association cloned by label or alias")
	}
}
