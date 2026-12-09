package filter_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filter"
)

func fields() []filter.Field {
	eq := []filter.Operator{{ID: "eq", Label: "is"}, {ID: "neq", Label: "is not"}}
	return []filter.Field{
		{ID: "project", Label: "Project", Kind: filter.Choice, Operators: eq, Options: []filter.Option{{ID: "p1", Label: "Atlas"}, {ID: "p2", Label: "Atlas"}, {ID: "p3", Label: "中文项目"}}},
		{ID: "status", Label: "Run status", Kind: filter.Choice, Operators: []filter.Operator{{ID: "in", Label: "is"}}, Options: []filter.Option{{ID: "running", Label: "Running"}, {ID: "locked", Label: "Unavailable", Disabled: true}, {ID: "idle", Label: "Idle"}}},
		{ID: "unread", Label: "Unread", Kind: filter.Choice, Operators: eq, Options: []filter.Option{{ID: "true", Label: "Yes"}, {ID: "false", Label: "No"}}},
		{ID: "model", Label: "Model / program", Kind: filter.Choice, Operators: eq, Options: []filter.Option{{ID: "model-a", Label: "Nova"}, {ID: "program", Label: "Local program"}}},
		{ID: "activity", Label: "Last activity", Kind: filter.Choice, Operators: []filter.Operator{{ID: "period", Label: "within"}}, Options: []filter.Option{{ID: "24h", Label: "Past 24 hours"}, {ID: "7d", Label: "Past 7 days"}}},
	}
}
func access(t *testing.T, tt *ui.Tester, role ui.Role, name string) ui.AccessInfo {
	t.Helper()
	a, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("missing %v %q", role, name)
	}
	return a
}
func click(t *testing.T, tt *ui.Tester, role ui.Role, name string) {
	t.Helper()
	a := access(t, tt, role, name)
	tt.ClickAt(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
	tt.Advance(time.Second)
}
func absent(t *testing.T, tt *ui.Tester, role ui.Role, name string) {
	t.Helper()
	if _, ok := tt.AccessByRole(role, name); ok {
		t.Fatalf("unexpected %v %q", role, name)
	}
}
func pick(t *testing.T, tt *ui.Tester, field, value string) {
	t.Helper()
	click(t, tt, ui.RoleButton, "Add filter")
	click(t, tt, ui.RoleMenuItem, field)
	click(t, tt, ui.RoleMenuItemRadio, value)
}

func TestArcImmediateSelectionReplacementAndDismissal(t *testing.T) {
	var state filter.State
	var values []filter.Condition
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(560).Children(func() {
			filter.Editor(c, &state, values, fields(), filter.Options{OnChange: func(next []filter.Condition) { values = next; changes++ }})
			ui.Box(c).Height(260)
			ui.Button(c, "Outside")
		})
	}, 600, 700)
	tt.SetLocale("en")
	click(t, tt, ui.RoleButton, "Add filter")
	click(t, tt, ui.RoleMenuItem, "Project")
	for _, name := range []string{"Apply", "Cancel", "Operator"} {
		absent(t, tt, ui.RoleButton, name)
	}
	absent(t, tt, ui.RoleTextField, "Search fields")
	if changes != 0 {
		t.Fatal("navigation emitted")
	}
	// Two host operators never introduce an operator page. Same-label choices use IDs.
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if changes != 1 || len(values) != 1 || values[0].ID != "project" || values[0].Operator != "eq" || values[0].Values[0] != "p2" {
		t.Fatalf("selection: %#v changes %d", values, changes)
	}
	absent(t, tt, ui.RoleMenuItemRadio, "Atlas")
	if !tt.Focused("Add filter") {
		t.Fatal("selection did not return focus")
	}
	click(t, tt, ui.RoleButton, "Add filter")
	click(t, tt, ui.RoleMenuItem, "Project")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if changes != 2 || len(values) != 1 || values[0].Values[0] != "p1" || values[0].ID != "project" {
		t.Fatalf("replacement %#v", values)
	}
	click(t, tt, ui.RoleButton, "Add filter")
	click(t, tt, ui.RoleMenuItem, "Run status")
	click(t, tt, ui.RoleButton, "Back to fields")
	access(t, tt, ui.RoleMenuItem, "Project")
	tt.Key(0, ui.KeyEscape)
	if changes != 2 || !tt.Focused("Add filter") {
		t.Fatal("Escape emitted or lost focus")
	}
	click(t, tt, ui.RoleButton, "Add filter")
	click(t, tt, ui.RoleMenuItem, "Unread")
	click(t, tt, ui.RoleButton, "Outside")
	absent(t, tt, ui.RoleMenuItemRadio, "Yes")
	if changes != 2 {
		t.Fatal("outside dismissal emitted")
	}
	click(t, tt, ui.RoleButton, "Clear all")
	if len(values) != 0 || changes != 3 {
		t.Fatal("clear contract")
	}
	absent(t, tt, ui.RoleButton, "Clear all")
	access(t, tt, ui.RoleText, "No filters applied")
}

func TestArcKeyboardParentFocusTypeaheadAndDisabledChoices(t *testing.T) {
	var state filter.State
	var values []filter.Condition
	tt := ui.NewTester(func(c *ui.Context) {
		filter.Editor(c, &state, values, fields(), filter.Options{OnChange: func(v []filter.Condition) { values = v }})
	}, 620, 650)
	tt.SetLocale("en")
	click(t, tt, ui.RoleButton, "Add filter")
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyRight)
	access(t, tt, ui.RoleMenuItemRadio, "Past 7 days")
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyEnter)
	access(t, tt, ui.RoleMenuItemRadio, "Past 7 days") // Back retains the parent field.
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeySpace)
	if len(values) != 1 || values[0].Field != "activity" || values[0].Values[0] != "7d" {
		t.Fatalf("keys %#v", values)
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	if !access(t, tt, ui.RoleMenuItemRadio, "Unavailable").Disabled {
		t.Fatal("disabled option semantics")
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if len(values) != 2 || values[1].Values[0] != "idle" {
		t.Fatalf("disabled skip %#v", values)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyU)
	tt.Key(0, ui.KeyN)
	tt.Key(0, ui.KeyEnter)
	access(t, tt, ui.RoleMenuItemRadio, "Yes")
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	click(t, tt, ui.RoleMenuItemRadio, "中文项目")
	if len(values) != 3 || values[2].Field != "project" || values[2].Values[0] != "p3" {
		t.Fatalf("CJK option identity %#v", values)
	}
}

func TestSessionVocabularyDynamicOptionsAndExternalOwnership(t *testing.T) {
	var state filter.State
	fs := fields()
	revision := uint64(0)
	scope := "one"
	changes := 0
	values := []filter.Condition{{ID: "a", Field: "status", Operator: "in", Values: []string{"running"}}, {ID: "b", Field: "unread", Operator: "eq", Values: []string{"true"}}}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(320).Children(func() {
			filter.Editor(c, &state, values, fs, filter.Options{Scope: scope, Revision: revision, OnChange: func(v []filter.Condition) { values = v; changes++ }})
		})
	}, 360, 800)
	tt.SetLocale("en")
	if p := filter.Validate(fs, values); len(p) != 0 {
		t.Fatal(p)
	}
	pick(t, tt, "Project", "中文项目")
	pick(t, tt, "Model / program", "Nova")
	pick(t, tt, "Last activity", "Past 24 hours")
	if len(values) != 5 || len(filter.Validate(fs, values)) != 0 {
		t.Fatalf("session config %#v", values)
	}
	fs[0].Options = fs[0].Options[:2]
	tt.Frame()
	if len(values) != 5 || changes != 3 || len(filter.Validate(fs, values)) != 1 {
		t.Fatal("option refresh dropped caller predicate")
	}
	pick(t, tt, "Project", "Atlas")
	if len(filter.Validate(fs, values)) != 0 || values[2].ID != "project" {
		t.Fatal("repair failed")
	}
	for _, stage := range []string{"fields", "values"} {
		click(t, tt, ui.RoleButton, "Add filter")
		if stage == "values" {
			click(t, tt, ui.RoleMenuItem, "Project")
		}
		revision++
		tt.Frame()
		absent(t, tt, ui.RoleMenuItem, "Project")
		absent(t, tt, ui.RoleMenuItemRadio, "Atlas")
	}
	click(t, tt, ui.RoleButton, "Add filter")
	click(t, tt, ui.RoleMenuItem, "Run status")
	scope = "two"
	tt.Frame()
	absent(t, tt, ui.RoleMenuItemRadio, "Running")
	click(t, tt, ui.RoleButton, "Add filter")
	values = nil
	tt.Frame()
	absent(t, tt, ui.RoleMenuItem, "Project")
	if changes != 4 {
		t.Fatal("external changes emitted")
	}
}

func TestPreserveUnknownIncompleteAndUnsupportedPredicates(t *testing.T) {
	fs := fields()
	fs = append(fs, filter.Field{ID: "title", Label: "Title", Kind: filter.Text, Operators: []filter.Operator{{ID: "contains", Label: "contains"}}})
	values := []filter.Condition{{ID: "old", Field: "missing", Operator: "eq", Values: []string{"lost"}}, {ID: "text", Field: "title", Operator: "contains", Text: "keep me"}, {ID: "other", Field: "project", Operator: "neq", Values: []string{"p1"}}, {ID: "partial", Field: "unread", Operator: "eq"}}
	var state filter.State
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		filter.Editor(c, &state, values, fs, filter.Options{OnChange: func(v []filter.Condition) { values = v; changes++ }})
	}, 700, 650)
	tt.SetLocale("en")
	if len(filter.Validate(fs, values)) != 2 {
		t.Fatal("invalid set accepted")
	}
	click(t, tt, ui.RoleButton, "Add filter")
	for _, name := range []string{"Title", "Project"} {
		if !access(t, tt, ui.RoleMenuItem, name).Disabled {
			t.Fatal("unsupported predicate silently converted")
		}
	}
	tt.Key(0, ui.KeyEscape)
	click(t, tt, ui.RoleButton, "Remove missing: Value unavailable")
	if changes != 1 || len(values) != 3 || values[0].Text != "keep me" || values[1].Operator != "neq" {
		t.Fatalf("preservation %#v", values)
	}
	pick(t, tt, "Unread", "Yes")
	if values[2].ID != "partial" || len(filter.Validate(fs, values)) != 0 {
		t.Fatal("incomplete repair")
	}
	values = append(values, filter.Condition{ID: "duplicate-field", Field: "unread", Operator: "eq", Values: []string{"false"}})
	tt.Frame()
	if len(filter.Validate(fs, values)) != 1 {
		t.Fatal("duplicate field accepted")
	}
	click(t, tt, ui.RoleButton, "Add filter")
	if !access(t, tt, ui.RoleMenuItem, "Unread").Disabled {
		t.Fatal("ambiguous replacement enabled")
	}
	if len(values) != 4 || changes != 2 {
		t.Fatal("caller conditions silently deduplicated")
	}
}

func TestInstancesRemovalFocusAndReadOnly(t *testing.T) {
	var states [2]filter.State
	var values [2][]filter.Condition
	disabled := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(500).Gap(30).Children(func() {
			for i := range states {
				c.Key(i)
				filter.Editor(c, &states[i], values[i], fields(), filter.Options{Disabled: disabled, Labels: filter.Labels{Add: []string{"First", "Second"}[i]}, OnChange: func(v []filter.Condition) { values[i] = v }})
			}
		})
	}, 540, 850)
	tt.SetLocale("en")
	click(t, tt, ui.RoleButton, "Second")
	click(t, tt, ui.RoleMenuItem, "Unread")
	click(t, tt, ui.RoleMenuItemRadio, "Yes")
	if len(values[0]) != 0 || len(values[1]) != 1 {
		t.Fatal("cross instance mutation")
	}
	click(t, tt, ui.RoleButton, "Second")
	click(t, tt, ui.RoleMenuItem, "Run status")
	click(t, tt, ui.RoleMenuItemRadio, "Running")
	click(t, tt, ui.RoleButton, "Remove Unread: Yes")
	if !tt.Focused("Remove Run status: Running") {
		t.Fatal("remove did not focus next chip")
	}
	click(t, tt, ui.RoleButton, "Remove Run status: Running")
	if !tt.Focused("Second") {
		t.Fatal("last remove did not return to owner")
	}
	disabled = true
	tt.Frame()
	if !access(t, tt, ui.RoleButton, "First").Disabled {
		t.Fatal("disabled semantics")
	}
}

func TestLongValuesAndOffsetSidebarPopup(t *testing.T) {
	fs := fields()
	fs[0].Options[0].Label = strings.Repeat("Readable 中文 project ", 5)
	values := []filter.Condition{{ID: "long", Field: "project", Operator: "eq", Values: []string{"p1"}}}
	var state filter.State
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Children(func() {
			ui.Box(c).Width(320)
			ui.Column(c).Width(320).Children(func() {
				filter.Editor(c, &state, values, fs, filter.Options{Stacked: true, OnChange: func(v []filter.Condition) { values = v }})
			})
		})
	}, 700, 800)
	tt.SetLocale("en")
	a := access(t, tt, ui.RoleButton, "Add filter")
	if a.Bounds.X < 320 || a.Bounds.X+a.Bounds.W > 640 {
		t.Fatal("sidebar action overflow")
	}
	click(t, tt, ui.RoleButton, "Add filter")
	panel := access(t, tt, ui.RoleDialog, "Add filter")
	if panel.Bounds.X < 320 || panel.Bounds.X+panel.Bounds.W > 640 {
		t.Fatalf("offset popup %+v", panel.Bounds)
	}
	click(t, tt, ui.RoleMenuItem, "Project")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if values[0].ID != "long" {
		t.Fatal("replacement changed stable ID")
	}
}

func TestDefaultPredicateReadOnlyAndFieldRefresh(t *testing.T) {
	fs := fields()
	fs[0].DefaultOperator = "neq"
	var state filter.State
	var values []filter.Condition
	readOnly := false
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		var changed func([]filter.Condition)
		if !readOnly {
			changed = func(v []filter.Condition) { values = v; changes++ }
		}
		filter.Editor(c, &state, values, fs, filter.Options{OnChange: changed})
	}, 640, 650)
	tt.SetLocale("en")
	pick(t, tt, "Project", "中文项目")
	if values[0].Operator != "neq" {
		t.Fatal("host predicate ignored")
	}
	click(t, tt, ui.RoleButton, "Add filter")
	click(t, tt, ui.RoleMenuItem, "Project")
	if !access(t, tt, ui.RoleMenuItemRadio, "中文项目").Checked {
		t.Fatal("current choice mark missing")
	}
	fs = fs[1:]
	tt.Frame()
	tt.Frame()
	access(t, tt, ui.RoleMenuItem, "Run status")
	if len(values) != 1 || changes != 1 || len(filter.Validate(fs, values)) != 1 {
		t.Fatal("removed field changed caller data")
	}
	tt.Key(0, ui.KeyEscape)
	readOnly = true
	tt.Frame()
	click(t, tt, ui.RoleButton, "Add filter")
	click(t, tt, ui.RoleMenuItem, "Unread")
	if !access(t, tt, ui.RoleMenuItemRadio, "Yes").Disabled {
		t.Fatal("read-only selection enabled")
	}
	tt.Key(0, ui.KeyEnter)
	if changes != 1 {
		t.Fatal("read-only emitted")
	}
}

func TestHostStorageValidation(t *testing.T) {
	fs := append(fields(),
		filter.Field{ID: "text", Kind: filter.Text, Operators: []filter.Operator{{ID: "contains"}, {ID: "empty", Unary: true}}},
		filter.Field{ID: "date", Kind: filter.Date, Operators: []filter.Operator{{ID: "after"}}},
		filter.Field{ID: "many", Kind: filter.Multiple, Operators: []filter.Operator{{ID: "in"}}, Options: []filter.Option{{ID: "a"}, {ID: "b"}}},
	)
	valid := []filter.Condition{{ID: "text", Field: "text", Operator: "empty"}, {ID: "date", Field: "date", Operator: "after", Text: "2026-11-15"}, {ID: "many", Field: "many", Operator: "in", Values: []string{"a", "b"}}}
	if p := filter.Validate(fs, valid); len(p) != 0 {
		t.Fatal(p)
	}
	for _, v := range []filter.Condition{
		{ID: "x", Field: "text", Operator: "contains", Text: " "},
		{ID: "x", Field: "text", Operator: "empty", Text: "unexpected"},
		{ID: "x", Field: "date", Operator: "after", Text: "2026-02-30"},
		{ID: "x", Field: "many", Operator: "in", Values: []string{"a", "a"}},
		{ID: "x", Field: "project", Operator: "unknown", Values: []string{"p1"}},
	} {
		if len(filter.Validate(fs, []filter.Condition{v})) == 0 {
			t.Fatalf("accepted invalid storage %#v", v)
		}
	}
}

func TestClickVariantDoesNotDrillOnHover(t *testing.T) {
	var state filter.State
	var values []filter.Condition
	tt := ui.NewTester(func(c *ui.Context) {
		filter.Editor(c, &state, values, fields(), filter.Options{MenuStyle: filter.ClickMenu, OnChange: func(v []filter.Condition) { values = v }})
	}, 900, 700)
	tt.SetLocale("en")
	click(t, tt, ui.RoleButton, "Add filter")
	a := access(t, tt, ui.RoleMenuItem, "Project")
	tt.Move(a.Bounds.X+40, a.Bounds.Y+16)
	tt.Advance(time.Second)
	access(t, tt, ui.RoleMenuItem, "Unread")
	absent(t, tt, ui.RoleMenuItemRadio, "Atlas")
	click(t, tt, ui.RoleMenuItem, "Project")
	access(t, tt, ui.RoleMenuItemRadio, "Atlas")
	if len(values) != 0 {
		t.Fatal("field entry emitted")
	}
}

func TestCascadingHoverKeepsParentAndPointerRoute(t *testing.T) {
	var state filter.State
	var values []filter.Condition
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(600).Children(func() {
			filter.Editor(c, &state, values, fields(), filter.Options{MenuStyle: filter.CascadingMenu, OnChange: func(v []filter.Condition) { values = v; changes++ }})
		})
	}, 1100, 800)
	tt.SetLocale("en")
	click(t, tt, ui.RoleMenuButton, "Add filter")
	a := access(t, tt, ui.RoleMenuItem, "Project")
	tt.Move(a.Bounds.X+50, a.Bounds.Y+16)
	tt.Advance(time.Second)
	parent := access(t, tt, ui.RoleMenu, "Add filter")
	child := access(t, tt, ui.RoleMenu, "Project")
	access(t, tt, ui.RoleMenuItem, "Unread")
	first := access(t, tt, ui.RoleMenuItemRadio, "Atlas")
	if delta := first.Bounds.Y - a.Bounds.Y; delta < -1 || delta > 1 {
		t.Fatalf("first value is not reachable horizontally: delta %v", delta)
	}
	if child.Bounds.X+child.Bounds.W > parent.Bounds.X+1 && child.Bounds.X < parent.Bounds.X+parent.Bounds.W-1 {
		t.Fatalf("submenu covers parent: parent %+v child %+v", parent.Bounds, child.Bounds)
	}
	// Travel horizontally into the child, then down to a value.
	startX, y := a.Bounds.X+50, a.Bounds.Y+16
	endX := child.Bounds.X + child.Bounds.W/2
	for i := 1; i <= 12; i++ {
		tt.Move(startX+(endX-startX)*float32(i)/12, y)
		tt.Advance(12 * time.Millisecond)
	}
	v := access(t, tt, ui.RoleMenuItemRadio, "中文项目")
	tt.Move(v.Bounds.X+40, v.Bounds.Y+16)
	tt.Advance(time.Second)
	access(t, tt, ui.RoleMenuItem, "Project")
	if changes != 0 {
		t.Fatal("moving into child committed")
	}
	click(t, tt, ui.RoleMenuItemRadio, "中文项目")
	if changes != 1 || len(values) != 1 || values[0].Values[0] != "p3" {
		t.Fatalf("leaf selection %#v changes %d", values, changes)
	}
	absent(t, tt, ui.RoleMenu, "Add filter")
	if !tt.Focused("Add filter") {
		t.Fatal("selection focus return")
	}
	click(t, tt, ui.RoleMenuButton, "Add filter")
	a = access(t, tt, ui.RoleMenuItem, "Project")
	tt.Move(a.Bounds.X+40, a.Bounds.Y+16)
	tt.Advance(time.Second)
	if !access(t, tt, ui.RoleMenuItemRadio, "中文项目").Checked {
		t.Fatal("current choice missing")
	}
	click(t, tt, ui.RoleMenuItemRadio, "Atlas")
	if changes != 2 || len(values) != 1 || values[0].ID != "project" || values[0].Values[0] != "p1" {
		t.Fatal("cascade replacement contract")
	}
}

func TestCascadingKeyboardInvalidOptionsAndOwnership(t *testing.T) {
	var state filter.State
	var values []filter.Condition
	fs := fields()
	revision := uint64(0)
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		filter.Editor(c, &state, values, fs, filter.Options{MenuStyle: filter.CascadingMenu, Revision: revision, OnChange: func(v []filter.Condition) { values = v; changes++ }})
	}, 1000, 800)
	tt.SetLocale("en")
	click(t, tt, ui.RoleMenuButton, "Add filter")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	access(t, tt, ui.RoleMenuItemRadio, "Running")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if len(values) != 1 || values[0].Values[0] != "idle" {
		t.Fatalf("disabled skip %#v", values)
	}
	click(t, tt, ui.RoleMenuButton, "Add filter")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEscape)
	absent(t, tt, ui.RoleMenuItemRadio, "Atlas")
	access(t, tt, ui.RoleMenuItem, "Project")
	tt.Key(0, ui.KeyRight)
	access(t, tt, ui.RoleMenuItemRadio, "Atlas")
	revision++
	tt.Frame()
	tt.Advance(time.Second)
	absent(t, tt, ui.RoleMenu, "Add filter")
	if changes != 1 {
		t.Fatal("navigation/replacement emitted")
	}
	click(t, tt, ui.RoleMenuButton, "Add filter")
	a := access(t, tt, ui.RoleMenuItem, "Project")
	tt.Move(a.Bounds.X+40, a.Bounds.Y+16)
	tt.Advance(time.Second)
	fs = fs[1:]
	tt.Frame()
	tt.Advance(time.Second)
	absent(t, tt, ui.RoleMenuItemRadio, "Atlas")
	access(t, tt, ui.RoleMenuItem, "Unread")
}

func TestCascadingEdgeFlipAndNarrowFallback(t *testing.T) {
	t.Run("flip", func(t *testing.T) {
		var state filter.State
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Row(c).Children(func() {
				ui.Box(c).Width(700)
				ui.Column(c).Width(320).Children(func() {
					filter.Editor(c, &state, nil, fields(), filter.Options{MenuStyle: filter.CascadingMenu, Stacked: true, OnChange: func([]filter.Condition) {}})
				})
			})
		}, 1100, 800)
		tt.SetLocale("en")
		click(t, tt, ui.RoleMenuButton, "Add filter")
		a := access(t, tt, ui.RoleMenuItem, "Project")
		tt.Move(a.Bounds.X+40, a.Bounds.Y+16)
		tt.Advance(time.Second)
		parent := access(t, tt, ui.RoleMenu, "Add filter")
		child := access(t, tt, ui.RoleMenu, "Project")
		if child.Bounds.X < 0 || child.Bounds.X+child.Bounds.W > 1100 || child.Bounds.X+child.Bounds.W > parent.Bounds.X+1 {
			t.Fatalf("edge submenu overlap/overflow: parent %+v child %+v", parent.Bounds, child.Bounds)
		}
	})
	t.Run("narrow", func(t *testing.T) {
		var state filter.State
		var values []filter.Condition
		tt := ui.NewTester(func(c *ui.Context) {
			filter.Editor(c, &state, values, fields(), filter.Options{MenuStyle: filter.CascadingMenu, OnChange: func(v []filter.Condition) { values = v }})
		}, 390, 800)
		tt.SetLocale("en")
		click(t, tt, ui.RoleButton, "Add filter")
		a := access(t, tt, ui.RoleMenuItem, "Project")
		tt.Move(a.Bounds.X+40, a.Bounds.Y+16)
		tt.Advance(time.Second)
		access(t, tt, ui.RoleMenuItem, "Project")
		absent(t, tt, ui.RoleMenuItemRadio, "Atlas")
		click(t, tt, ui.RoleMenuItem, "Project")
		click(t, tt, ui.RoleMenuItemRadio, "中文项目")
		if len(values) != 1 {
			t.Fatal("narrow click fallback")
		}
		tt.SetSize(700, 800)
		tt.Advance(time.Second)
		click(t, tt, ui.RoleButton, "Add filter")
		a = access(t, tt, ui.RoleMenuItem, "Project")
		tt.Move(a.Bounds.X+40, a.Bounds.Y+16)
		tt.Advance(time.Second)
		absent(t, tt, ui.RoleMenuItemRadio, "Atlas")
	})
}

func TestCascadingResizeAndIndependentClickInstance(t *testing.T) {
	var states [2]filter.State
	var values [2][]filter.Condition
	changes := [2]int{}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(600).Gap(24).Children(func() {
			for i := range states {
				c.Key(i)
				style := filter.ClickMenu
				if i == 1 {
					style = filter.CascadingMenu
				}
				filter.Editor(c, &states[i], values[i], fields(), filter.Options{MenuStyle: style, Labels: filter.Labels{Add: []string{"Click filters", "Cascade filters"}[i]}, OnChange: func(v []filter.Condition) { values[i] = v; changes[i]++ }})
			}
		})
	}, 1100, 900)
	tt.SetLocale("en")
	click(t, tt, ui.RoleMenuButton, "Cascade filters")
	a := access(t, tt, ui.RoleMenuItem, "Project")
	tt.Move(a.Bounds.X+40, a.Bounds.Y+16)
	tt.Advance(time.Second)
	access(t, tt, ui.RoleMenuItemRadio, "中文项目")
	tt.SetSize(390, 900)
	tt.Advance(time.Second)
	absent(t, tt, ui.RoleMenuItemRadio, "中文项目")
	access(t, tt, ui.RoleButton, "Cascade filters")
	if changes[0] != 0 || changes[1] != 0 {
		t.Fatal("resize emitted")
	}
	tt.SetSize(1100, 900)
	tt.Advance(time.Second)
	click(t, tt, ui.RoleMenuButton, "Cascade filters")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	click(t, tt, ui.RoleMenuItemRadio, "中文项目")
	if len(values[0]) != 0 || len(values[1]) != 1 || changes[1] != 1 {
		t.Fatal("cross-instance cascade mutation")
	}
	click(t, tt, ui.RoleButton, "Click filters")
	a = access(t, tt, ui.RoleMenuItem, "Unread")
	tt.Move(a.Bounds.X+40, a.Bounds.Y+16)
	tt.Advance(time.Second)
	absent(t, tt, ui.RoleMenuItemRadio, "Yes")
	click(t, tt, ui.RoleMenuItem, "Unread")
	click(t, tt, ui.RoleMenuItemRadio, "Yes")
	if len(values[0]) != 1 || values[0][0].Field != "unread" || values[1][0].Field != "project" || changes != [2]int{1, 1} {
		t.Fatalf("instance ownership %#v %v", values, changes)
	}
}

func TestCascadeOptionIDsAreScopedToTheirField(t *testing.T) {
	fs := []filter.Field{
		{ID: "unread", Label: "Unread", Kind: filter.Choice, Operators: []filter.Operator{{ID: "eq"}}, Options: []filter.Option{{ID: "true", Label: "Yes"}, {ID: "false", Label: "No"}}},
		{ID: "pinned", Label: "Pinned", Kind: filter.Choice, Operators: []filter.Operator{{ID: "eq"}}, Options: []filter.Option{{ID: "true", Label: "Yes"}, {ID: "false", Label: "No"}}},
	}
	var state filter.State
	values := []filter.Condition{{ID: "a", Field: "unread", Operator: "eq", Values: []string{"true"}}, {ID: "b", Field: "pinned", Operator: "eq", Values: []string{"false"}}}
	tt := ui.NewTester(func(c *ui.Context) {
		filter.Editor(c, &state, values, fs, filter.Options{MenuStyle: filter.CascadingMenu, OnChange: func(v []filter.Condition) { values = v }})
	}, 1100, 800)
	tt.SetLocale("en")
	click(t, tt, ui.RoleMenuButton, "Add filter")
	a := access(t, tt, ui.RoleMenuItem, "Unread")
	tt.Move(a.Bounds.X+40, a.Bounds.Y+16)
	tt.Advance(time.Second)
	if !access(t, tt, ui.RoleMenuItemRadio, "Yes").Checked {
		t.Fatal("Unread choice")
	}
	a = access(t, tt, ui.RoleMenuItem, "Pinned")
	tt.Move(a.Bounds.X+40, a.Bounds.Y+16)
	tt.Advance(time.Second)
	if !access(t, tt, ui.RoleMenuItemRadio, "No").Checked {
		t.Fatal("Pinned choice reused another field")
	}
	click(t, tt, ui.RoleMenuItemRadio, "Yes")
	if len(values) != 2 || values[0].ID != "a" || values[0].Values[0] != "true" || values[1].ID != "b" || values[1].Values[0] != "true" {
		t.Fatalf("field ownership %#v", values)
	}
}

func TestClickMenuKeyboardBackFromEmptyOptions(t *testing.T) {
	fs := fields()
	var state filter.State
	var values []filter.Condition
	enter := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.OnWindowShortcut(0, ui.KeyEnter, func() { enter++ })
		filter.Editor(c, &state, values, fs, filter.Options{OnChange: func(v []filter.Condition) { values = v }})
	}, 900, 800)
	tt.SetLocale("en")
	click(t, tt, ui.RoleButton, "Add filter")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	access(t, tt, ui.RoleMenuItemRadio, "Atlas")
	fs[0].Options = nil
	tt.Frame()
	tt.Advance(time.Second)
	absent(t, tt, ui.RoleMenuItemRadio, "Atlas")
	tt.Key(0, ui.KeyEnter)
	if enter != 0 {
		t.Fatal("empty value list passed Enter to the window")
	}
	tt.Key(0, ui.KeyLeft)
	access(t, tt, ui.RoleMenuItem, "Project")
	if len(values) != 0 {
		t.Fatal("option refresh emitted a selection")
	}
}

func TestCascadeKeyboardContinuesAfterFieldRemoval(t *testing.T) {
	fs := fields()
	var state filter.State
	var values []filter.Condition
	tt := ui.NewTester(func(c *ui.Context) {
		filter.Editor(c, &state, values, fs, filter.Options{MenuStyle: filter.CascadingMenu, OnChange: func(v []filter.Condition) { values = v }})
	}, 1000, 800)
	tt.SetLocale("en")
	click(t, tt, ui.RoleMenuButton, "Add filter")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	access(t, tt, ui.RoleMenuItemRadio, "Atlas")
	fs = fs[1:]
	tt.Frame()
	tt.Advance(time.Second)
	absent(t, tt, ui.RoleMenuItemRadio, "Atlas")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	access(t, tt, ui.RoleMenuItemRadio, "Running")
	if len(values) != 0 {
		t.Fatal("field refresh emitted a selection")
	}
}

func TestClickMenuClosesWhenDisabled(t *testing.T) {
	for _, change := range []string{"disabled", "ancestor disabled", "no fields"} {
		t.Run(change, func(t *testing.T) {
			var state filter.State
			fs := fields()
			disabled := false
			ancestorDisabled := false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).FillWidth().Disabled(ancestorDisabled).Children(func() {
					filter.Editor(c, &state, nil, fs, filter.Options{Disabled: disabled, OnChange: func([]filter.Condition) { t.Fatal("dismissal emitted a selection") }})
				})
			}, 900, 800)
			tt.SetLocale("en")
			click(t, tt, ui.RoleButton, "Add filter")
			click(t, tt, ui.RoleMenuItem, "Project")
			value := access(t, tt, ui.RoleMenuItemRadio, "中文项目").Bounds
			switch change {
			case "disabled":
				disabled = true
			case "ancestor disabled":
				ancestorDisabled = true
			default:
				fs = nil
			}
			tt.Frame()
			tt.Advance(time.Second)
			add := access(t, tt, ui.RoleButton, "Add filter")
			if !add.Disabled || add.Expanded {
				t.Fatalf("unavailable trigger reports disabled=%t expanded=%t", add.Disabled, add.Expanded)
			}
			absent(t, tt, ui.RoleDialog, "Add filter")
			tt.ClickAt(value.X+value.W/2, value.Y+value.H/2)
			tt.Key(0, ui.KeyEnter)
			absent(t, tt, ui.RoleDialog, "Add filter")
			disabled, ancestorDisabled, fs = false, false, fields()
			tt.Frame()
			absent(t, tt, ui.RoleDialog, "Add filter")
		})
	}
}

func TestRemovalFocusSurvivesDuplicateConditionIDs(t *testing.T) {
	var state filter.State
	values := []filter.Condition{
		{ID: "duplicate", Field: "project", Operator: "eq", Values: []string{"p1"}},
		{ID: "duplicate", Field: "status", Operator: "in", Values: []string{"running"}},
		{ID: "duplicate", Field: "unread", Operator: "eq", Values: []string{"true"}},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		filter.Editor(c, &state, values, fields(), filter.Options{OnChange: func(v []filter.Condition) { values = v }})
	}, 900, 800)
	tt.SetLocale("en")
	click(t, tt, ui.RoleButton, "Remove Run status: Running")
	if len(values) != 2 || values[0].Field != "project" || values[1].Field != "unread" || !tt.Focused("Remove Unread: Yes") {
		t.Fatalf("removing the middle duplicate: %+v, next focused = %t", values, tt.Focused("Remove Unread: Yes"))
	}
	click(t, tt, ui.RoleButton, "Remove Project: Atlas")
	if !tt.Focused("Remove Unread: Yes") {
		t.Fatal("removal did not move focus to the surviving condition")
	}
}

func TestClickMenuKeyboardKeepsOptionIdentityAfterReorder(t *testing.T) {
	fs := fields()
	var state filter.State
	var values []filter.Condition
	tt := ui.NewTester(func(c *ui.Context) {
		filter.Editor(c, &state, values, fs, filter.Options{OnChange: func(v []filter.Condition) { values = v }})
	}, 900, 800)
	tt.SetLocale("en")
	click(t, tt, ui.RoleButton, "Add filter")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnd)
	opts := fs[0].Options
	opts[0], opts[2] = opts[2], opts[0]
	tt.Frame()
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyEnter)
	if len(values) != 1 || values[0].Values[0] != "p3" {
		t.Fatalf("reordered choices changed the active ID: %+v", values)
	}
}

func TestEditorEmitsDetachedSnapshotAndUsesHostAdoption(t *testing.T) {
	for _, variant := range []struct {
		name  string
		style filter.MenuStyle
		role  ui.Role
	}{
		{"click", filter.ClickMenu, ui.RoleButton},
		{"cascade", filter.CascadingMenu, ui.RoleMenuButton},
	} {
		t.Run(variant.name, func(t *testing.T) {
			var state filter.State
			original := []filter.Condition{{ID: "keep", Field: "status", Operator: "in", Values: []string{"running"}}}
			values := original
			changes := 0
			tt := ui.NewTester(func(c *ui.Context) {
				filter.Editor(c, &state, values, fields(), filter.Options{MenuStyle: variant.style, OnChange: func(next []filter.Condition) {
					changes++
					if changes == 1 {
						if len(next) != 2 || next[1].Field != "project" || next[1].Values[0] != "p3" {
							t.Fatalf("unexpected full snapshot: %+v", next)
						}
						next[0].Values[0] = "idle"
						next[0].ID = "adopted"
					}
					values = next
				}})
			}, 1000, 800)
			tt.SetLocale("en")
			click(t, tt, variant.role, "Add filter")
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyRight)
			click(t, tt, ui.RoleMenuItemRadio, "中文项目")
			if original[0].ID != "keep" || original[0].Values[0] != "running" {
				t.Fatalf("host adoption mutated original data: %+v", original)
			}
			click(t, tt, ui.RoleButton, "Remove Project: 中文项目")
			if changes != 2 || len(values) != 1 || values[0].ID != "adopted" || values[0].Values[0] != "idle" {
				t.Fatalf("removal lost host-adopted data: %+v, changes=%d", values, changes)
			}
		})
	}
}

func TestRemoveFocusAcrossFieldRefresh(t *testing.T) {
	fs := fields()
	var state filter.State
	values := []filter.Condition{{ID: "keep", Field: "project", Operator: "eq", Values: []string{"p1"}}}
	tt := ui.NewTester(func(c *ui.Context) {
		filter.Editor(c, &state, values, fs, filter.Options{OnChange: func(next []filter.Condition) { values = next }})
	}, 640, 480)
	tt.SetLocale("en")
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Remove Project: Atlas") {
		t.Fatal("remove button did not receive focus")
	}
	fs[0].Options[0].Disabled = true
	tt.Frame()
	if !tt.Focused("Remove Project: Atlas") {
		t.Fatal("gaining an attention icon lost remove focus")
	}
	fs[0].Options[0].Disabled = false
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if len(values) != 0 {
		t.Fatal("remove action lost its keyboard owner")
	}
}

func TestRTLFilterNavigationAndTabPriority(t *testing.T) {
	for _, v := range []struct {
		name  string
		style filter.MenuStyle
		role  ui.Role
	}{
		{"click", filter.ClickMenu, ui.RoleButton}, {"cascade", filter.CascadingMenu, ui.RoleMenuButton},
	} {
		t.Run(v.name, func(t *testing.T) {
			var state filter.State
			changes, tabs := 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.OnWindowShortcut(0, ui.KeyTab, func() { tabs++ })
				filter.Editor(c, &state, nil, fields(), filter.Options{MenuStyle: v.style, OnChange: func([]filter.Condition) { changes++ }})
			}, 1000, 650)
			tt.SetDirection(ui.RightToLeft)
			tt.SetLocale("en")
			click(t, tt, v.role, "Add filter")
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyLeft)
			access(t, tt, ui.RoleMenuItemRadio, "Atlas")
			tt.Key(0, ui.KeyRight)
			absent(t, tt, ui.RoleMenuItemRadio, "Atlas")
			tt.Key(0, ui.KeyLeft)
			tt.Key(0, ui.KeyTab)
			absent(t, tt, ui.RoleMenuItem, "Project")
			if tabs != 0 || changes != 0 || !tt.Focused("Add filter") {
				t.Fatalf("dismissal: host tabs=%d changes=%d focus returned=%v", tabs, changes, tt.Focused("Add filter"))
			}
		})
	}
}

func TestUnmountDropsPaintedFilterMenus(t *testing.T) {
	for _, menu := range []struct {
		name          string
		style         filter.MenuStyle
		role, trigger ui.Role
	}{
		{"click", filter.ClickMenu, ui.RoleDialog, ui.RoleButton},
		{"cascade", filter.CascadingMenu, ui.RoleMenu, ui.RoleMenuButton},
	} {
		t.Run(menu.name, func(t *testing.T) {
			var state filter.State
			mounted := true
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(30).Background(ui.Hex("#ccddee")).Children(func() {
					if mounted {
						filter.Editor(c.Key("filter"), &state, nil, fields(), filter.Options{
							MenuStyle: menu.style, OnChange: func([]filter.Condition) {},
						})
					}
				})
			}, 960, 480)
			tt.SetLocale("en")
			click(t, tt, menu.trigger, "Add filter")
			popup := access(t, tt, menu.role, "Add filter")
			x, y := int(popup.Bounds.X+popup.Bounds.W)-12, int(popup.Bounds.Y)+20
			canvas := tt.Image().RGBAAt(959, y)
			if tt.Image().RGBAAt(x, y) == canvas {
				t.Fatal("sample misses the painted filter menu")
			}
			mounted = false
			tt.Frame()
			if tt.Image().RGBAAt(x, y) != canvas {
				t.Fatal("unmounted filter left its menu painted")
			}
		})
	}
}

func TestFilterHostResetReturnsFocusFromMenu(t *testing.T) {
	var state filter.State
	var revision uint64
	tt := ui.NewTester(func(c *ui.Context) {
		filter.Editor(c, &state, nil, fields(), filter.Options{
			Revision: revision, OnChange: func([]filter.Condition) {},
		})
	}, 640, 480)
	tt.SetLocale("en")
	click(t, tt, ui.RoleButton, "Add filter")
	access(t, tt, ui.RoleMenuItem, "Project")
	if tt.Focused("Add filter") {
		t.Fatal("menu did not take focus")
	}
	revision++
	tt.Frame()
	absent(t, tt, ui.RoleMenuItem, "Project")
	if !tt.Focused("Add filter") {
		t.Fatal("revision reset lost focus from the closing menu")
	}
}

func TestFilterRemountStartsWithClosedMenu(t *testing.T) {
	for _, tc := range []struct {
		name    string
		style   filter.MenuStyle
		trigger ui.Role
	}{
		{"click", filter.ClickMenu, ui.RoleButton},
		{"cascade", filter.CascadingMenu, ui.RoleMenuButton},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state filter.State
			mounted := true
			changes := 0
			tt := ui.NewTester(func(c *ui.Context) {
				if mounted {
					filter.Editor(c.Key("filters"), &state, nil, fields(), filter.Options{
						MenuStyle: tc.style, OnChange: func([]filter.Condition) { changes++ },
					})
				}
			}, 960, 480)
			tt.SetLocale("en")
			click(t, tt, tc.trigger, "Add filter")
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyRight)
			access(t, tt, ui.RoleMenuItemRadio, "Atlas")

			mounted = false
			tt.Frame()
			mounted = true
			tt.Frame()
			tt.Advance(time.Second)
			if a := access(t, tt, tc.trigger, "Add filter"); a.Expanded {
				t.Fatal("remount reopened the retired menu")
			}
			absent(t, tt, ui.RoleMenuItemRadio, "Atlas")
			click(t, tt, tc.trigger, "Add filter")
			access(t, tt, ui.RoleMenuItem, "Project")
			if changes != 0 {
				t.Fatalf("navigation or remount emitted %d changes", changes)
			}
		})
	}
}

func TestFilterResizeReturnsFocusToNewTrigger(t *testing.T) {
	for _, tc := range []struct {
		name     string
		from, to int
		trigger  ui.Role
	}{
		{"click to cascade", 640, 960, ui.RoleButton},
		{"cascade to click", 960, 640, ui.RoleMenuButton},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state filter.State
			tt := ui.NewTester(func(c *ui.Context) {
				filter.Editor(c, &state, nil, fields(), filter.Options{MenuStyle: filter.CascadingMenu})
			}, tc.from, 480)
			tt.SetLocale("en")
			click(t, tt, tc.trigger, "Add filter")
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyRight)
			access(t, tt, ui.RoleMenuItemRadio, "Atlas")
			tt.SetSize(tc.to, 480)
			tt.Advance(time.Second)
			absent(t, tt, ui.RoleMenuItemRadio, "Atlas")
			if !tt.Focused("Add filter") {
				t.Fatal("resizing across menu styles lost keyboard focus")
			}
		})
	}
}

func TestFilterWindowHideDismissesOpenMenu(t *testing.T) {
	for _, tc := range []struct {
		name    string
		style   filter.MenuStyle
		trigger ui.Role
	}{
		{"click", filter.ClickMenu, ui.RoleButton},
		{"cascade", filter.CascadingMenu, ui.RoleMenuButton},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state filter.State
			tt := ui.NewTester(func(c *ui.Context) {
				filter.Editor(c, &state, nil, fields(), filter.Options{MenuStyle: tc.style})
			}, 960, 480)
			tt.SetLocale("en")
			click(t, tt, tc.trigger, "Add filter")
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyRight)
			access(t, tt, ui.RoleMenuItemRadio, "Atlas")
			tt.SetWindowHidden(true)
			tt.SetWindowHidden(false)
			tt.Advance(time.Second)
			absent(t, tt, ui.RoleMenuItemRadio, "Atlas")
			if a := access(t, tt, tc.trigger, "Add filter"); a.Expanded {
				t.Fatal("menu remained open after the window was hidden")
			}
		})
	}
}

func TestFilterChipToggleReduceMotionMidRunNoGhostExit(t *testing.T) {
	var state filter.State
	conds := []filter.Condition{{Field: "project", Operator: "eq", Values: []string{"p1"}}}
	reduceMotion := false
	tt := ui.NewTester(func(c *ui.Context) {
		filter.Editor(c, &state, conds, fields(), filter.Options{
			ReduceMotion: reduceMotion,
			OnChange:     func(next []filter.Condition) { conds = next },
		})
	}, 960, 240)
	tt.SetLocale("en")
	tt.Frame()
	tt.Advance(time.Second)

	// Toggle ReduceMotion on while the chip stays mounted: it must override the
	// transition with instant completion rather than leaving an exit ghost.
	reduceMotion = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("toggling ReduceMotion=true mid-run scheduled unexpected chip exit animation")
	}
	if !tt.HasText("Atlas") {
		t.Fatal("mounted chip disappeared after toggling ReduceMotion=true")
	}

	// Removing the chip while ReduceMotion is true must also finish immediately.
	conds = nil
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("removing chip under ReduceMotion=true scheduled exit animation")
	}
	if tt.HasText("Atlas") {
		t.Fatal("removed chip left an exit ghost under ReduceMotion=true")
	}
}
