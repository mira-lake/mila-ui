package mila

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestUsageDrilldownDoesNotRelabelPreviousSelection(t *testing.T) {
	s := UsageDetailsState{}
	ref := UsageRef{Source: "usage", Window: "w", Version: "v"}
	a := UsageDetailQuery{Day: "day-a", Model: "model-a", Page: 1}
	s.Apply(s.Begin(ref, a), UsageDetailSnapshot{Rows: []UsageDetailRow{{ID: "same", Label: "old model"}}}, "")
	s.Selected, s.SelectedText = "same", "previous model full text"
	if !s.Apply(s.Begin(ref, a), UsageDetailSnapshot{}, "temporary failure") || s.SelectedText == "" || len(s.Snapshot.Rows) != 1 {
		t.Fatal("same-query failure discarded prior reading")
	}
	old := s.Begin(ref, a)
	b := a
	b.Model = "model-b"
	s.Begin(ref, b)
	if s.Selected != "" || s.SelectedText != "" || s.Loaded || len(s.Snapshot.Rows) != 0 {
		t.Fatal("previous-query text now appears under a different model query")
	}
	if s.Apply(old, UsageDetailSnapshot{Rows: []UsageDetailRow{{ID: "late"}}}, "") {
		t.Fatal("old query response applied")
	}
}

func TestManagedReadonlyCanReloadWithoutWritePermission(t *testing.T) {
	for _, agent := range []bool{false, true} {
		for _, connected := range []bool{false, true} {
			var calls []string
			op := ManagedOperation{Ref: ManagedRef{ID: "read-only", Source: "managed", Window: "w"}}
			agentState := ManagedAgentState{Operation: op}
			resourceState := ManagedResourceEditorState{Operation: op, Kind: ManagedRole, PublicBody: false}
			agentOptions := ManagedAgentOptions{}
			resourceOptions := ManagedResourceEditorOptions{}
			if connected {
				agentOptions.Change = func(x ManagedAgentChange) { calls = append(calls, x.Request.Operation) }
				resourceOptions.Change = func(x ManagedResourceChange) { calls = append(calls, x.Request.Operation) }
			}
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Children(func() {
					if agent {
						ManagedAgentEditor(c, &agentState, agentOptions)
					} else {
						ManagedResourceEditor(c, &resourceState, resourceOptions)
					}
				})
			}, 600, 1800)
			a, ok := tt.AccessByRole(ui.RoleButton, "重读")
			if !ok || a.Disabled == connected {
				t.Fatalf("reload availability: agent=%v connected=%v", agent, connected)
			}
			for _, label := range []string{"保存", "删除"} {
				a, ok := tt.AccessByRole(ui.RoleButton, label)
				if !ok || !a.Disabled {
					t.Fatal("write enabled", label)
				}
			}
			if connected {
				if err := tt.Click("重读"); err != nil {
					t.Fatal(err)
				}
				if len(calls) != 1 || calls[0] != "reload" {
					t.Fatal("reload not dispatched", calls)
				}
				a, _ = tt.AccessByRole(ui.RoleButton, "重读")
				if !a.Disabled {
					t.Fatal("repeated read not serialized")
				}
			}
		}
	}
}

func TestManagedListWritesRejectStaleDisplayedVersion(t *testing.T) {
	for _, agent := range []bool{false, true} {
		for _, stale := range []bool{false, true} {
			calls := 0
			op := ManagedOperation{Ref: ManagedRef{ID: "definition", Source: "definitions", Window: "w"}, Version: 2}
			version := uint64(2)
			if stale {
				version = 1
			}
			agents := ManagedAgentListState{}
			resources := ManagedResourceListState{Kind: ManagedRole}
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Children(func() {
					if agent {
						ManagedAgentList(c, &agents, ManagedAgentListOptions{Rows: []ManagedAgentRow{{Ref: op.Ref, Version: version, Operation: &op}}, Change: func(ManagedRequest) { calls++ }})
					} else {
						ManagedResourceList(c, &resources, ManagedResourceListOptions{Rows: []ManagedResourceRow{{Ref: op.Ref, Version: version, Operation: &op, Kind: ManagedRole}}, Remove: func(ManagedResourceRow) { calls++ }})
					}
				})
			}, 600, 1000)
			label := "移除"
			if agent {
				label = "设为新建默认"
			}
			a, ok := tt.AccessByRole(ui.RoleButton, label)
			if !ok || a.Disabled != stale {
				t.Fatalf("stale row write: agent=%v stale=%v", agent, stale)
			}
			if !stale {
				if err := tt.Click(label); err != nil {
					t.Fatal(err)
				}
				if calls != 1 {
					t.Fatal("current row action lost")
				}
			}
		}
	}
}
