package filter_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filter"
	"testing"
)

func fields() []filter.Field {
	return []filter.Field{
		{ID: "title", Label: "Title", Kind: filter.Text, Operators: []filter.Operator{{ID: "contains", Label: "contains"}}},
		{ID: "project", Label: "Project", Kind: filter.Choice, Operators: []filter.Operator{{ID: "eq", Label: "is"}}, Options: []filter.Option{{ID: "p1", Label: "Same"}, {ID: "p2", Label: "Same"}}},
		{ID: "status", Label: "Run status", Kind: filter.Multiple, Operators: []filter.Operator{{ID: "in", Label: "any of"}}, Options: []filter.Option{{ID: "running", Label: "Running"}, {ID: "idle", Label: "Idle"}}},
		{ID: "unread", Label: "Unread", Kind: filter.Choice, Operators: []filter.Operator{{ID: "eq", Label: "is"}}, Options: []filter.Option{{ID: "true", Label: "Yes"}, {ID: "false", Label: "No"}}},
		{ID: "activity", Label: "Last active", Kind: filter.Date, Operators: []filter.Operator{{ID: "after", Label: "after"}}},
	}
}
func click(t *testing.T, tt *ui.Tester, role ui.Role, name string) {
	t.Helper()
	a, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("missing %v %q", role, name)
	}
	tt.ClickAt(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
}
func choose(t *testing.T, tt *ui.Tester, label string, steps int) {
	t.Helper()
	if label == "Field" {
		click(t, tt, ui.RoleButton, "Field "+fields()[steps-1].ID)
		return
	}
	if label == "Value" {
		click(t, tt, ui.RoleRadio, []string{"Value p1", "Value p2"}[steps-1])
		return
	}
	click(t, tt, ui.RolePopUpButton, label)
	for range steps {
		tt.Key(0, ui.KeyDown)
	}
	tt.Key(0, ui.KeyEnter)
}
func TestDraftSubmitCancelReplaceAndClear(t *testing.T) {
	var s filter.State
	var values []filter.Condition
	changes := 0
	rev := uint64(0)
	scope := "one"
	fs := fields()
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(560).Children(func() {
			c.Key("filter")
			filter.Editor(c, &s, values, fs, filter.Options{Scope: scope, Revision: rev, OnChange: func(v []filter.Condition) { values = v; changes++ }})
		})
	}, 600, 700)
	tt.SetLocale("en")
	click(t, tt, ui.RoleButton, "Add condition")
	choose(t, tt, "Field", 1)
	choose(t, tt, "Operator", 1)
	click(t, tt, ui.RoleTextField, "Value")
	tt.Type("中文 Atlas")
	if len(values) != 0 || changes != 0 {
		t.Fatal("draft leaked")
	}
	click(t, tt, ui.RoleButton, "Cancel")
	if changes != 0 {
		t.Fatal("cancel emitted")
	}
	click(t, tt, ui.RoleButton, "Add condition")
	choose(t, tt, "Field", 1)
	choose(t, tt, "Operator", 1)
	click(t, tt, ui.RoleTextField, "Value")
	tt.Type("中文 Atlas")
	click(t, tt, ui.RoleButton, "Apply")
	if len(values) != 1 || values[0].Text != "中文 Atlas" || changes != 1 {
		t.Fatalf("commit %#v changes %d", values, changes)
	}
	id := values[0].ID
	click(t, tt, ui.RoleButton, "Edit "+id)
	click(t, tt, ui.RoleTextField, "Value")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("changed")
	click(t, tt, ui.RoleButton, "Apply")
	if values[0].ID != id || values[0].Text != "changed" {
		t.Fatal("edit failed")
	}
	click(t, tt, ui.RoleButton, "Edit "+id)
	rev++
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Apply"); ok {
		t.Fatal("equal external replacement kept draft")
	}
	click(t, tt, ui.RoleButton, "Edit "+id)
	scope = "two"
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Apply"); ok {
		t.Fatal("scope draft leaked")
	}
	values = []filter.Condition{{ID: "foreign", Field: "missing", Operator: "eq", Text: "retained"}}
	tt.Frame()
	if len(values) != 1 || changes != 2 {
		t.Fatal("external update emitted or dropped")
	}
	click(t, tt, ui.RoleButton, "Remove foreign")
	if len(values) != 0 || changes != 3 {
		t.Fatal("remove failed")
	}
	click(t, tt, ui.RoleButton, "Add condition")
	click(t, tt, ui.RoleButton, "Clear all")
	if len(values) != 0 || changes != 4 {
		t.Fatal("clear failed")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Apply"); ok {
		t.Fatal("clear left draft")
	}
}
func TestSessionVocabularyAndInvalidPreservation(t *testing.T) {
	fs := fields()
	values := []filter.Condition{{ID: "a", Field: "status", Operator: "in", Values: []string{"running"}}, {ID: "b", Field: "unread", Operator: "eq", Values: []string{"true"}}, {ID: "c", Field: "project", Operator: "eq", Values: []string{"p2"}}, {ID: "d", Field: "activity", Operator: "after", Text: "2026-11-15"}}
	if p := filter.Validate(fs, values); len(p) != 0 {
		t.Fatal(p)
	}
	fs[1].Options = fs[1].Options[:1]
	if p := filter.Validate(fs, values); len(p) != 1 || p[0].Index != 2 {
		t.Fatal(p)
	}
	for _, v := range []filter.Condition{{ID: "x", Field: "unknown"}, {ID: "x", Field: "title", Operator: "eq"}, {ID: "x", Field: "activity", Operator: "after", Text: "2026-02-30"}, {ID: "x", Field: "status", Operator: "in", Values: []string{"running", "running"}}} {
		if len(filter.Validate(fs, []filter.Condition{v})) != 1 {
			t.Fatalf("accepted %#v", v)
		}
	}
	var s filter.State
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(300).Children(func() {
			filter.Editor(c, &s, values, fs, filter.Options{Stacked: true, OnChange: func(v []filter.Condition) { changes++ }})
		})
	}, 340, 900)
	tt.SetLocale("en")
	tt.Frame()
	if changes != 0 || values[2].Values[0] != "p2" {
		t.Fatal("invalid silently altered")
	}
	click(t, tt, ui.RoleButton, "Edit c")
	choose(t, tt, "Value", 1)
	click(t, tt, ui.RoleButton, "Cancel")
	if changes != 0 {
		t.Fatal("repair cancel emitted")
	}
}
func TestIndependentInstancesAndDynamicDraft(t *testing.T) {
	var states [2]filter.State
	var values [2][]filter.Condition
	fs := fields()
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(500).Children(func() {
			for i := range states {
				c.Key(i)
				filter.Editor(c, &states[i], values[i], fs, filter.Options{OnChange: func(v []filter.Condition) { values[i] = v }})
			}
		})
	}, 540, 900)
	tt.SetLocale("en")
	click(t, tt, ui.RoleButton, "Add condition")
	choose(t, tt, "Field", 2)
	choose(t, tt, "Operator", 1)
	choose(t, tt, "Value", 2)
	fs[1].Options = fs[1].Options[:1]
	tt.Frame()
	a, _ := tt.AccessByRole(ui.RoleButton, "Apply")
	if !a.Disabled {
		t.Fatal("expired draft can commit")
	}
	fs = fields()
	tt.Frame()
	click(t, tt, ui.RoleButton, "Apply")
	if len(values[0]) != 1 || values[0][0].Values[0] != "p2" || len(values[1]) != 0 {
		t.Fatalf("identity/instance mismatch %#v", values)
	}
}

func TestEscapeUnaryDisabledAndExternalClear(t *testing.T) {
	var s filter.State
	values := []filter.Condition{{ID: "a", Field: "title", Operator: "contains", Text: "old"}}
	fs := fields()
	fs[0].Operators = append(fs[0].Operators, filter.Operator{ID: "empty", Label: "is empty", Unary: true})
	disabled := false
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(480).Children(func() {
			filter.Editor(c, &s, values, fs, filter.Options{Disabled: disabled, OnChange: func(v []filter.Condition) { values = v; changes++ }})
		})
	}, 520, 650)
	tt.SetLocale("en")
	click(t, tt, ui.RoleButton, "Edit a")
	click(t, tt, ui.RoleTextField, "Value")
	tt.Type("draft")
	tt.Key(0, ui.KeyEscape)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Apply"); ok {
		t.Fatal("escape retained editor")
	}
	if changes != 0 {
		t.Fatal("escape committed")
	}
	click(t, tt, ui.RoleButton, "Edit a")
	choose(t, tt, "Operator", 1)
	click(t, tt, ui.RoleButton, "Apply")
	if values[0].Operator != "empty" || values[0].Text != "" || changes != 1 {
		t.Fatalf("unary %#v %d", values, changes)
	}
	disabled = true
	tt.Frame()
	a, _ := tt.AccessByRole(ui.RoleButton, "Add condition")
	if !a.Disabled {
		t.Fatal("not disabled")
	}
	disabled = false
	tt.Frame()
	click(t, tt, ui.RoleButton, "Edit a")
	values = nil
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Apply"); ok {
		t.Fatal("external clear retained editor")
	}
	if changes != 1 {
		t.Fatal("external clear emitted")
	}
}

func TestMultipleDraftKeyboardAndPopupEscape(t *testing.T) {
	var state filter.State
	var values []filter.Condition
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(320).Children(func() {
			filter.Editor(c, &state, values, fields(), filter.Options{Stacked: true, OnChange: func(v []filter.Condition) { values = v; changes++ }})
		})
	}, 360, 800)
	tt.SetLocale("en")
	click(t, tt, ui.RoleButton, "Add condition")
	choose(t, tt, "Field", 3)
	choose(t, tt, "Operator", 1)
	click(t, tt, ui.RoleComboBox, "Value")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEscape)
	if changes != 0 {
		t.Fatal("multiple draft emitted")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Apply"); !ok {
		t.Fatal("popup Escape discarded whole draft")
	}
	click(t, tt, ui.RoleButton, "Apply")
	if len(values) != 1 || len(values[0].Values) != 2 || changes != 1 {
		t.Fatalf("multi %#v changes=%d", values, changes)
	}
}

func TestProgressiveSearchEnterAndOutsideCancel(t *testing.T) {
	var state filter.State
	var values []filter.Condition
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(480).Gap(20).Children(func() {
			filter.Editor(c, &state, values, fields(), filter.Options{OnChange: func(v []filter.Condition) { values = v; changes++ }})
			ui.Box(c).Height(360)
			ui.Button(c, "Outside")
		})
	}, 520, 700)
	tt.SetLocale("en")
	click(t, tt, ui.RoleButton, "Add condition")
	if _, ok := tt.AccessByRole(ui.RoleTextField, "Value"); ok {
		t.Fatal("value editor disclosed before field selection")
	}
	click(t, tt, ui.RoleTextField, "Field")
	tt.Type("Title")
	tt.Key(0, ui.KeyEnter)
	tt.Type("中文 keyboard")
	tt.Key(0, ui.KeyEnter)
	if len(values) != 1 || values[0].Text != "中文 keyboard" || changes != 1 {
		t.Fatalf("progressive keyboard submit %#v %d", values, changes)
	}
	click(t, tt, ui.RoleButton, "Edit "+values[0].ID)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("discard this")
	click(t, tt, ui.RoleButton, "Outside")
	if values[0].Text != "中文 keyboard" || changes != 1 {
		t.Fatal("outside press committed draft")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Apply"); ok {
		t.Fatal("outside press retained popover")
	}
}

func TestPopoverOwnershipWhenSwitchingInstances(t *testing.T) {
	var states [2]filter.State
	var values [2][]filter.Condition
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Gap(40).Children(func() {
			for i := range states {
				c.Key(i)
				ui.Column(c).Width(320).Children(func() {
					filter.Editor(c, &states[i], values[i], fields(), filter.Options{Labels: filter.Labels{Add: []string{"Add A", "Add B"}[i]}, OnChange: func(v []filter.Condition) { values[i] = v }})
				})
			}
		})
	}, 760, 700)
	tt.SetLocale("en")
	click(t, tt, ui.RoleButton, "Add A")
	choose(t, tt, "Field", 1)
	click(t, tt, ui.RoleTextField, "Value")
	tt.Type("uncommitted A")
	click(t, tt, ui.RoleButton, "Add B")
	choose(t, tt, "Field", 1)
	click(t, tt, ui.RoleTextField, "Value")
	tt.Type("committed B")
	click(t, tt, ui.RoleButton, "Apply")
	if len(values[0]) != 0 || len(values[1]) != 1 || values[1][0].Text != "committed B" {
		t.Fatalf("popover ownership %#v", values)
	}
	click(t, tt, ui.RoleButton, "Add A")
	choose(t, tt, "Field", 1)
	a, _ := tt.AccessByRole(ui.RoleTextField, "Value")
	if a.Value != "" {
		t.Fatalf("old instance draft resurfaced %q", a.Value)
	}
}

func TestSidebarPopoverStaysWithItsToolbar(t *testing.T) {
	var state filter.State
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Gap(20).Children(func() {
			ui.Box(c).Width(360)
			ui.Column(c).Width(320).Children(func() { filter.Editor(c, &state, nil, fields(), filter.Options{Stacked: true}) })
		})
	}, 760, 700)
	tt.SetLocale("en")
	click(t, tt, ui.RoleButton, "Add condition")
	panel, ok := tt.AccessByRole(ui.RolePopup, "Edit")
	if !ok {
		t.Fatal("missing popover")
	}
	toolbar, ok := tt.AccessByRole(ui.RoleGroup, "Match all conditions")
	if !ok {
		t.Fatal("missing toolbar")
	}
	if panel.Bounds.X < toolbar.Bounds.X-1 || panel.Bounds.X+panel.Bounds.W > toolbar.Bounds.X+toolbar.Bounds.W+1 {
		t.Fatalf("popover drifted from sidebar: panel=%v toolbar=%v", panel.Bounds, toolbar.Bounds)
	}
}

func TestLongChipUsesTheSidebarReadingWidth(t *testing.T) {
	var state filter.State
	fs := fields()
	fs[0].Label = "Model / program"
	values := []filter.Condition{{ID: "long", Field: "title", Operator: "contains", Text: "中文模型 Atlas reasoning program with a long descriptive value for session filtering"}}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(320).Children(func() { filter.Editor(c, &state, values, fs, filter.Options{Stacked: true}) })
	}, 360, 600)
	tt.SetLocale("en")
	chip, ok := tt.AccessByRole(ui.RoleButton, "Edit long")
	if !ok {
		t.Fatal("missing long condition")
	}
	if chip.Bounds.H > 90 || chip.Bounds.W > 294 {
		t.Fatalf("long condition lost its reading width: %v", chip.Bounds)
	}
}
