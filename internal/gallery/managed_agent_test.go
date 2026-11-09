package gallery

import (
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestManagedSyntheticConsumersKeepIndependentOwners(t *testing.T) {
	d := NewManagedAgentDemo()
	if len(d.Models) != 2 || d.Models[0].Operation.Ref == d.Models[1].Operation.Ref {
		t.Fatal("same-name owners conflated")
	}
	d.Models[1].Draft.Skills[0] = "changed"
	if d.Models[0].Draft.Skills[0] == "changed" {
		t.Fatal("drafts shared")
	}
	r := NewManagedResourceDemo()
	if len(r.Editors) != 15 || len(r.Editors[1].Draft.Files) != 2 || r.Editors[2].Draft.MCP.Env[1].Edit.Intent() != mila.KeepSecret {
		t.Fatal("missing resource variants")
	}
}
