package mila

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func nativeAcceptRow(id, name string) *NativeResourceRow {
	ref := ManagedRef{ID: id, Source: "native", Window: "w"}
	return &NativeResourceRow{Ref: ref, Version: 1, Operation: &ManagedOperation{Ref: ref, Version: 1}, Name: name, Actions: map[string]bool{"trust": true}}
}
func TestNativeHookBatchMatchesVisibleRows(t *testing.T) {
	a, b := nativeAcceptRow("a", "visible"), nativeAcceptRow("b", "hidden")
	s := NativeResourcesState{Kind: NativeHook, Categories: map[NativeResourceKind]*NativeResourceCategory{NativeHook: {Query: "visible", Rows: []*NativeResourceRow{a, b}}}}
	var got []ProgramIntent
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			NativeResourcesSettings(c, &s, NativeResourcesOptions{ProgramsOptions: ProgramsOptions{Intent: func(x ProgramIntent) { got = append(got, x) }}})
		})
	}, 700, 1500)
	if err := tt.Click("允许本页所见定义"); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Request.Ref != a.Ref {
		t.Fatalf("trusted hidden/nonmatching rows: %+v", got)
	}
}
func TestUnavailableHookBatchCannotBypassRowCapability(t *testing.T) {
	a := nativeAcceptRow("a", "visible")
	s := NativeResourcesState{Kind: NativeHook, Categories: map[NativeResourceKind]*NativeResourceCategory{NativeHook: {Unavailable: "unsupported", Rows: []*NativeResourceRow{a}}}}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			NativeResourcesSettings(c, &s, NativeResourcesOptions{ProgramsOptions: ProgramsOptions{Intent: func(ProgramIntent) { t.Fatal("unsupported category mutated") }}})
		})
	}, 700, 1500)
	aNode, ok := tt.AccessByRole(ui.RoleButton, "允许本页所见定义")
	if !ok || !aNode.Disabled {
		t.Fatal("batch bypasses unsupported category")
	}
}
func TestDerivedBooleanIntentsUseNewChoice(t *testing.T) {
	ref := ManagedRef{ID: "program", Source: "programs", Window: "w"}
	state := ProgramsState{Rows: []*ProgramRow{{Ref: ref, Version: 1, Operation: &ManagedOperation{Ref: ref, Version: 1}, Name: "program", Supported: true}}}
	var got []ProgramIntent
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			ProgramsSettings(c, &state, ProgramsOptions{Width: 390, Intent: func(x ProgramIntent) { got = append(got, x) }})
		})
	}, 390, 1400)
	if err := tt.Click("管理"); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Value != "true" {
		t.Fatalf("new selection reverted before intent: %+v", got)
	}
	agent := ManagedAgentState{Writable: true}
	tt = ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			ManagedAgentEditor(c, &agent, ManagedAgentOptions{Skills: []ManagedChoice{{ID: "a", Label: "技能A"}}})
		})
	}, 600, 1800)
	if err := tt.Click("技能A"); err != nil {
		t.Fatal(err)
	}
	if len(agent.Draft.Skills) != 1 || agent.Draft.Skills[0] != "a" {
		t.Fatal("managed choice lost new value")
	}
}
func TestSyncBatchCannotRetargetLaterOriginalRow(t *testing.T) {
	refA := ManagedRef{ID: "a", Source: "sync", Window: "w"}
	refB := ManagedRef{ID: "b", Source: "sync", Window: "w"}
	a := &SyncSourceRow{Ref: refA, Version: 1, Operation: &ManagedOperation{Ref: refA, Version: 1}, Selected: true, Available: true}
	b := &SyncSourceRow{Ref: refB, Version: 1, Operation: &ManagedOperation{Ref: refB, Version: 1}, Selected: true, Available: true}
	s := PluginsSyncState{SyncOpen: true}
	var got []ProgramIntent
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			PluginsSyncSettings(c, &s, PluginsSyncOptions{SelectedSources: []*SyncSourceRow{a, b}, ProgramsOptions: ProgramsOptions{Intent: func(x ProgramIntent) { got = append(got, x); b.Ref.Source = "replacement"; b.Operation.Ref = b.Ref }}})
		})
	}, 700, 1400)
	if err := tt.Click("立即同步所选来源"); err != nil {
		t.Fatal(err)
	}
	for _, x := range got {
		if x.Request.Ref.Source != "sync" {
			t.Fatalf("batch adopted later row identity: %+v", got)
		}
	}
}

func TestReadOnlyNativeCatalogHasNoLiveMutationButton(t *testing.T) {
	r := nativeAcceptRow("x", "read-only")
	r.Actions = map[string]bool{"enable": true}
	s := NativeResourcesState{Kind: NativeSkill, Categories: map[NativeResourceKind]*NativeResourceCategory{NativeSkill: {Rows: []*NativeResourceRow{r}}}}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() { NativeResourcesSettings(c, &s, NativeResourcesOptions{}) })
	}, 700, 1200)
	a, ok := tt.AccessByRole(ui.RoleButton, "启用")
	if !ok || !a.Disabled {
		t.Fatal("missing host mutation still appears enabled")
	}
}

func TestPluginOverviewRoutesToSameSyncState(t *testing.T) {
	s := PluginsSyncState{}
	opened, returned := false, false
	opts := PluginsSyncOptions{OpenSync: func() { opened = true }, ReturnToPlugins: func() { returned = true }}
	tt := ui.NewTester(func(c *ui.Context) { ui.Column(c).Fill().Children(func() { WorkbenchPluginOverview(c, &s, opts) }) }, 600, 700)
	if err := tt.Click("记忆同步"); err != nil {
		t.Fatal(err)
	}
	if !opened || s.SyncOpen {
		t.Fatal("route also opened an unrelated inline view")
	}
	tt = ui.NewTester(func(c *ui.Context) { ui.Column(c).Fill().Children(func() { MemorySyncSettings(c, &s, opts) }) }, 600, 1000)
	if err := tt.Click("返回插件总览"); err != nil {
		t.Fatal(err)
	}
	if !returned {
		t.Fatal("standalone N20 has no route back")
	}
}
