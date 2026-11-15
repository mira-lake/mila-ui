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
	click(t, tt, ui.RoleButton, "Remove missing: lost")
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

func TestMouseHoverEntersValuesWithoutCommitting(t *testing.T) {
	var state filter.State
	var values []filter.Condition
	changes := 0
	fs := append(fields(), filter.Field{ID: "unsupported", Label: "Unsupported", Kind: filter.Text})
	tt := ui.NewTester(func(c *ui.Context) {
		filter.Editor(c, &state, values, fs, filter.Options{OnChange: func(v []filter.Condition) { values = v; changes++ }})
	}, 640, 700)
	tt.SetLocale("en")
	click(t, tt, ui.RoleButton, "Add filter")
	a := access(t, tt, ui.RoleMenuItem, "Project")
	tt.Move(a.Bounds.X+40, a.Bounds.Y+16)
	tt.Advance(time.Second)
	access(t, tt, ui.RoleMenuItemRadio, "Atlas")
	if changes != 0 || len(values) != 0 {
		t.Fatal("hover committed a predicate")
	}
	// Moving across values only highlights, and never applies.
	v := access(t, tt, ui.RoleMenuItemRadio, "中文项目")
	tt.Move(v.Bounds.X+60, v.Bounds.Y+16)
	tt.Advance(time.Second)
	if changes != 0 {
		t.Fatal("value hover committed")
	}
	tt.Key(0, ui.KeyLeft)
	tt.Advance(time.Second)
	access(t, tt, ui.RoleMenuItem, "Project")
	tt.Frame()
	access(t, tt, ui.RoleMenuItem, "Project") // Stationary mouse after Back cannot reenter.
	// A disabled field never drills in.
	a = access(t, tt, ui.RoleMenuItem, "Unsupported")
	tt.Move(a.Bounds.X+50, a.Bounds.Y+16)
	tt.Advance(time.Second)
	access(t, tt, ui.RoleMenuItem, "Project")
	a = access(t, tt, ui.RoleMenuItem, "Unread")
	tt.Move(a.Bounds.X+50, a.Bounds.Y+16)
	tt.Advance(time.Second)
	access(t, tt, ui.RoleMenuItemRadio, "Yes")
	click(t, tt, ui.RoleMenuItemRadio, "No")
	if changes != 1 || len(values) != 1 || values[0].Field != "unread" || values[0].Values[0] != "false" {
		t.Fatalf("leaf choice %#v changes %d", values, changes)
	}
}

func TestCoarsePointerKeepsTapEntryAndHoverOwnership(t *testing.T) {
	var state filter.State
	var values []filter.Condition
	scope := "one"
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		filter.Editor(c, &state, values, fields(), filter.Options{Scope: scope, OnChange: func(v []filter.Condition) { values = v; changes++ }})
	}, 640, 700)
	tt.SetLocale("en")
	tt.SetPreferences(ui.Preferences{NoHover: true, Pointer: ui.PointerCoarse})
	tt.UsePointer(ui.PointerTouch, 0)
	click(t, tt, ui.RoleButton, "Add filter")
	a := access(t, tt, ui.RoleMenuItem, "Project")
	tt.Move(a.Bounds.X+40, a.Bounds.Y+16)
	tt.Advance(time.Second)
	access(t, tt, ui.RoleMenuItem, "Project")
	absent(t, tt, ui.RoleMenuItemRadio, "Atlas")
	click(t, tt, ui.RoleMenuItem, "Project")
	access(t, tt, ui.RoleMenuItemRadio, "Atlas")
	tt.Key(0, ui.KeyEscape)
	tt.UsePointer(ui.PointerMouse, 0)
	tt.SetPreferences(ui.Preferences{})
	click(t, tt, ui.RoleButton, "Add filter")
	a = access(t, tt, ui.RoleMenuItem, "Run status")
	tt.Move(a.Bounds.X+50, a.Bounds.Y+16)
	tt.Advance(time.Second)
	access(t, tt, ui.RoleMenuItemRadio, "Running")
	scope = "two"
	tt.Frame()
	absent(t, tt, ui.RoleMenuItemRadio, "Running")
	if changes != 0 || len(values) != 0 {
		t.Fatal("hover or scope switch emitted")
	}
}

func TestHoverPassThroughAndDismissalCancelPendingEntry(t *testing.T) {
	var state filter.State
	var values []filter.Condition
	revision := uint64(0)
	tt := ui.NewTester(func(c *ui.Context) {
		filter.Editor(c, &state, values, fields(), filter.Options{Revision: revision, OnChange: func(v []filter.Condition) { values = v }})
	}, 640, 700)
	tt.SetLocale("en")
	click(t, tt, ui.RoleButton, "Add filter")
	a := access(t, tt, ui.RoleMenuItem, "Project")
	tt.Move(a.Bounds.X+50, a.Bounds.Y+16)
	tt.Advance(30 * time.Millisecond)
	a = access(t, tt, ui.RoleMenuItem, "Unread")
	tt.Move(a.Bounds.X+50, a.Bounds.Y+16)
	tt.Advance(time.Second)
	access(t, tt, ui.RoleMenuItemRadio, "Yes")
	if len(values) != 0 {
		t.Fatal("passing a field committed")
	}
	tt.Key(0, ui.KeyEscape)
	click(t, tt, ui.RoleButton, "Add filter")
	a = access(t, tt, ui.RoleMenuItem, "Project")
	tt.Move(a.Bounds.X+50, a.Bounds.Y+16)
	tt.Advance(20 * time.Millisecond)
	revision++
	tt.Frame()
	tt.Advance(time.Second)
	absent(t, tt, ui.RoleMenuItemRadio, "Atlas")
	absent(t, tt, ui.RoleMenuItem, "Project")
	if len(values) != 0 {
		t.Fatal("dismissed hover emitted")
	}
}
