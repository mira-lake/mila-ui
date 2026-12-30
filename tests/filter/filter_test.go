package filter_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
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

func access(t *testing.T, tt *ui.Tester, role ui.AccessRole, name string) ui.AccessInfo {
	t.Helper()
	a, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("missing %v %q", role, name)
	}
	return a
}

func click(t *testing.T, tt *ui.Tester, role ui.AccessRole, name string) {
	t.Helper()
	a := access(t, tt, role, name)
	tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	tt.Advance(time.Second)
}

func absent(t *testing.T, tt *ui.Tester, role ui.AccessRole, name string) {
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
	values := ui.NewSignalFunc([]filter.Condition(nil), nil)
	changes := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(560)).Children(func() {
			filter.Editor(&state, values, fields(), filter.Options{OnChange: func(next []filter.Condition) { values.Set(next); changes++ }})
			ui.Box().Style(s.Height(260))
			ui.Button("Outside")
		})
	}, testkit.WithSize(600, 700))
	h.SetLocale("en")
	click(t, h.Tester, ui.RoleButton, "Add filter")
	click(t, h.Tester, ui.RoleMenuItem, "Project")
	for _, name := range []string{"Apply", "Cancel", "Operator"} {
		absent(t, h.Tester, ui.RoleButton, name)
	}
	absent(t, h.Tester, ui.RoleTextField, "Search fields")
	if changes != 0 {
		t.Fatal("navigation emitted")
	}
	// Two host operators never introduce an operator page. Same-label choices use IDs.
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	cur := values.Peek()
	if changes != 1 || len(cur) != 1 || cur[0].ID != "project" || cur[0].Operator != "eq" || cur[0].Values[0] != "p2" {
		t.Fatalf("selection: %#v changes %d", cur, changes)
	}
	absent(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
	if !h.Focused("Add filter") {
		t.Fatal("selection did not return focus")
	}
	click(t, h.Tester, ui.RoleButton, "Add filter")
	click(t, h.Tester, ui.RoleMenuItem, "Project")
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeyEnter)
	cur = values.Peek()
	if changes != 2 || len(cur) != 1 || cur[0].Values[0] != "p1" || cur[0].ID != "project" {
		t.Fatalf("replacement %#v", cur)
	}
	click(t, h.Tester, ui.RoleButton, "Add filter")
	click(t, h.Tester, ui.RoleMenuItem, "Run status")
	click(t, h.Tester, ui.RoleButton, "Back to fields")
	access(t, h.Tester, ui.RoleMenuItem, "Project")
	h.Key(0, ui.KeyEscape)
	if changes != 2 || !h.Focused("Add filter") {
		t.Fatal("Escape emitted or lost focus")
	}
	click(t, h.Tester, ui.RoleButton, "Add filter")
	click(t, h.Tester, ui.RoleMenuItem, "Unread")
	click(t, h.Tester, ui.RoleButton, "Outside")
	absent(t, h.Tester, ui.RoleMenuItemRadio, "Yes")
	if changes != 2 {
		t.Fatal("outside dismissal emitted")
	}
	click(t, h.Tester, ui.RoleButton, "Clear all")
	if len(values.Peek()) != 0 || changes != 3 {
		t.Fatal("clear contract")
	}
	absent(t, h.Tester, ui.RoleButton, "Clear all")
	access(t, h.Tester, ui.RoleText, "No filters applied")
}

func TestArcKeyboardParentFocusTypeaheadAndDisabledChoices(t *testing.T) {
	var state filter.State
	values := ui.NewSignalFunc([]filter.Condition(nil), nil)
	h := testkit.New(t, func() {
		filter.Editor(&state, values, fields(), filter.Options{OnChange: func(v []filter.Condition) { values.Set(v) }})
	}, testkit.WithSize(620, 650))
	h.SetLocale("en")
	click(t, h.Tester, ui.RoleButton, "Add filter")
	h.Key(0, ui.KeyEnd)
	h.Key(0, ui.KeyRight)
	access(t, h.Tester, ui.RoleMenuItemRadio, "Past 7 days")
	h.Key(0, ui.KeyLeft)
	h.Key(0, ui.KeyEnter)
	access(t, h.Tester, ui.RoleMenuItemRadio, "Past 7 days") // Back retains the parent field.
	h.Key(0, ui.KeyEnd)
	h.Key(0, ui.KeySpace)
	cur := values.Peek()
	if len(cur) != 1 || cur[0].Field != "activity" || cur[0].Values[0] != "7d" {
		t.Fatalf("keys %#v", cur)
	}
	h.Key(0, ui.KeyUp)
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyRight)
	if !access(t, h.Tester, ui.RoleMenuItemRadio, "Unavailable").Disabled {
		t.Fatal("disabled option semantics")
	}
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	cur = values.Peek()
	if len(cur) != 2 || cur[1].Values[0] != "idle" {
		t.Fatalf("disabled skip %#v", cur)
	}
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyU)
	h.Key(0, ui.KeyN)
	h.Key(0, ui.KeyEnter)
	access(t, h.Tester, ui.RoleMenuItemRadio, "Yes")
	h.Key(0, ui.KeyEscape)
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeyEnter)
	click(t, h.Tester, ui.RoleMenuItemRadio, "中文项目")
	cur = values.Peek()
	if len(cur) != 3 || cur[2].Field != "project" || cur[2].Values[0] != "p3" {
		t.Fatalf("CJK option identity %#v", cur)
	}
}

func TestSessionVocabularyDynamicOptionsAndExternalOwnership(t *testing.T) {
	var state filter.State
	fs := fields()
	fsSig := ui.NewSignalFunc(fs, nil)
	changes := 0
	values := ui.NewSignalFunc([]filter.Condition{
		{ID: "a", Field: "status", Operator: "in", Values: []string{"running"}},
		{ID: "b", Field: "unread", Operator: "eq", Values: []string{"true"}},
	}, nil)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320)).Children(func() {
			filter.Editor(&state, values, fsSig, filter.Options{
				OnChange: func(v []filter.Condition) { values.Set(v); changes++ },
			})
		})
	}, testkit.WithSize(360, 800))
	h.SetLocale("en")
	if p := filter.Validate(fs, values.Peek()); len(p) != 0 {
		t.Fatal(p)
	}
	pick(t, h.Tester, "Project", "中文项目")
	pick(t, h.Tester, "Model / program", "Nova")
	pick(t, h.Tester, "Last activity", "Past 24 hours")
	if len(values.Peek()) != 5 || len(filter.Validate(fs, values.Peek())) != 0 {
		t.Fatalf("session config %#v", values.Peek())
	}
	fs[0].Options = fs[0].Options[:2]
	fsSig.Set(fs)
	h.Frame()
	if len(values.Peek()) != 5 || changes != 3 || len(filter.Validate(fs, values.Peek())) != 1 {
		t.Fatal("option refresh dropped caller predicate")
	}
	pick(t, h.Tester, "Project", "Atlas")
	if len(filter.Validate(fs, values.Peek())) != 0 || values.Peek()[2].ID != "project" {
		t.Fatal("repair failed")
	}
	for _, stage := range []string{"fields", "values"} {
		click(t, h.Tester, ui.RoleButton, "Add filter")
		if stage == "values" {
			click(t, h.Tester, ui.RoleMenuItem, "Project")
		}
		if !state.Open() {
			t.Fatalf("%s: expected state.Open() == true", stage)
		}
		state.Dismiss()
		h.Frame()
		if state.Open() {
			t.Fatalf("%s: expected state.Open() == false after Dismiss", stage)
		}
		absent(t, h.Tester, ui.RoleMenuItem, "Project")
		absent(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
	}
	click(t, h.Tester, ui.RoleButton, "Add filter")
	click(t, h.Tester, ui.RoleMenuItem, "Run status")
	state.Dismiss()
	h.Frame()
	absent(t, h.Tester, ui.RoleMenuItemRadio, "Running")
	click(t, h.Tester, ui.RoleButton, "Add filter")
	values.Set(nil)
	h.Frame()
	absent(t, h.Tester, ui.RoleMenuItem, "Project")
	if changes != 4 {
		t.Fatal("external changes emitted")
	}
}

func TestPreserveUnknownIncompleteAndUnsupportedPredicates(t *testing.T) {
	fs := fields()
	fs = append(fs, filter.Field{ID: "title", Label: "Title", Kind: filter.Text, Operators: []filter.Operator{{ID: "contains", Label: "contains"}}})
	values := ui.NewSignalFunc([]filter.Condition{
		{ID: "old", Field: "missing", Operator: "eq", Values: []string{"lost"}},
		{ID: "text", Field: "title", Operator: "contains", Text: "keep me"},
		{ID: "other", Field: "project", Operator: "neq", Values: []string{"p1"}},
		{ID: "partial", Field: "unread", Operator: "eq"},
	}, nil)
	var state filter.State
	changes := 0
	h := testkit.New(t, func() {
		filter.Editor(&state, values, fs, filter.Options{OnChange: func(v []filter.Condition) { values.Set(v); changes++ }})
	}, testkit.WithSize(700, 650))
	h.SetLocale("en")
	if len(filter.Validate(fs, values.Peek())) != 2 {
		t.Fatal("invalid set accepted")
	}
	click(t, h.Tester, ui.RoleButton, "Add filter")
	for _, name := range []string{"Title", "Project"} {
		if !access(t, h.Tester, ui.RoleMenuItem, name).Disabled {
			t.Fatal("unsupported predicate silently converted")
		}
	}
	h.Key(0, ui.KeyEscape)
	click(t, h.Tester, ui.RoleButton, "Remove missing: Value unavailable")
	cur := values.Peek()
	if changes != 1 || len(cur) != 3 || cur[0].Text != "keep me" || cur[1].Operator != "neq" {
		t.Fatalf("preservation %#v", cur)
	}
	pick(t, h.Tester, "Unread", "Yes")
	cur = values.Peek()
	if cur[2].ID != "partial" || len(filter.Validate(fs, cur)) != 0 {
		t.Fatal("incomplete repair")
	}
	values.Set(append(slices.Clone(cur), filter.Condition{ID: "duplicate-field", Field: "unread", Operator: "eq", Values: []string{"false"}}))
	h.Frame()
	if len(filter.Validate(fs, values.Peek())) != 1 {
		t.Fatal("duplicate field accepted")
	}
	click(t, h.Tester, ui.RoleButton, "Add filter")
	if !access(t, h.Tester, ui.RoleMenuItem, "Unread").Disabled {
		t.Fatal("ambiguous replacement enabled")
	}
	if len(values.Peek()) != 4 || changes != 2 {
		t.Fatal("caller conditions silently deduplicated")
	}
}

func TestInstancesRemovalFocusAndReadOnly(t *testing.T) {
	var states [2]filter.State
	values := [2]*ui.Signal[[]filter.Condition]{
		ui.NewSignalFunc([]filter.Condition(nil), nil),
		ui.NewSignalFunc([]filter.Condition(nil), nil),
	}
	disabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(500), s.Gap(30)).Children(func() {
			for i := range states {
				idx := i
				filter.Editor(&states[idx], values[idx], fields(), filter.Options{
					Labels:   filter.Labels{Add: prop.Str([]string{"First", "Second"}[idx])},
					OnChange: func(v []filter.Condition) { values[idx].Set(v) },
				}).Disabled(disabled)
			}
		})
	}, testkit.WithSize(540, 850))
	h.SetLocale("en")
	click(t, h.Tester, ui.RoleButton, "Second")
	click(t, h.Tester, ui.RoleMenuItem, "Unread")
	click(t, h.Tester, ui.RoleMenuItemRadio, "Yes")
	if len(values[0].Peek()) != 0 || len(values[1].Peek()) != 1 {
		t.Fatal("cross instance mutation")
	}
	click(t, h.Tester, ui.RoleButton, "Second")
	click(t, h.Tester, ui.RoleMenuItem, "Run status")
	click(t, h.Tester, ui.RoleMenuItemRadio, "Running")
	click(t, h.Tester, ui.RoleButton, "Remove Unread: Yes")
	if !h.Focused("Remove Run status: Running") {
		t.Fatal("remove did not focus next chip")
	}
	click(t, h.Tester, ui.RoleButton, "Remove Run status: Running")
	if !h.Focused("Second") {
		t.Fatal("last remove did not return to owner")
	}
	disabled.Set(true)
	h.Frame()
	if !access(t, h.Tester, ui.RoleButton, "First").Disabled {
		t.Fatal("disabled semantics")
	}
}

func TestLongValuesAndOffsetSidebarPopup(t *testing.T) {
	fs := fields()
	fs[0].Options[0].Label = strings.Repeat("Readable 中文 project ", 5)
	values := ui.NewSignalFunc([]filter.Condition{{ID: "long", Field: "project", Operator: "eq", Values: []string{"p1"}}}, nil)
	var state filter.State
	h := testkit.New(t, func() {
		ui.Row().Children(func() {
			ui.Box().Style(s.Width(320))
			ui.Column().Style(s.Width(320)).Children(func() {
				filter.Editor(&state, values, fs, filter.Options{Stacked: true, OnChange: func(v []filter.Condition) { values.Set(v) }})
			})
		})
	}, testkit.WithSize(700, 800))
	h.SetLocale("en")
	a := access(t, h.Tester, ui.RoleButton, "Add filter")
	if a.Bounds.X < 320 || a.Bounds.X+a.Bounds.W > 640 {
		t.Fatal("sidebar action overflow")
	}
	click(t, h.Tester, ui.RoleButton, "Add filter")
	panel := access(t, h.Tester, ui.RoleDialog, "Add filter")
	if panel.Bounds.X < 320 || panel.Bounds.X+panel.Bounds.W > 640 {
		t.Fatalf("offset popup %+v", panel.Bounds)
	}
	click(t, h.Tester, ui.RoleMenuItem, "Project")
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeyEnter)
	if values.Peek()[0].ID != "long" {
		t.Fatal("replacement changed stable ID")
	}
}

func TestDefaultPredicateReadOnlyAndFieldRefresh(t *testing.T) {
	fs := fields()
	fs[0].DefaultOperator = "neq"
	fsSig := ui.NewSignalFunc(fs, nil)
	var state filter.State
	values := ui.NewSignalFunc([]filter.Condition(nil), nil)
	readOnly := ui.NewSignal(false)
	changes := 0
	h := testkit.New(t, func() {
		ui.DynamicOn(readOnly.Get, func(ro bool) {
			var onChange func([]filter.Condition)
			if !ro {
				onChange = func(v []filter.Condition) { values.Set(v); changes++ }
			}
			filter.Editor(&state, values, fsSig, filter.Options{
				OnChange: onChange,
			})
		})
	}, testkit.WithSize(640, 650))
	h.SetLocale("en")
	pick(t, h.Tester, "Project", "中文项目")
	if values.Peek()[0].Operator != "neq" {
		t.Fatal("host predicate ignored")
	}
	click(t, h.Tester, ui.RoleButton, "Add filter")
	click(t, h.Tester, ui.RoleMenuItem, "Project")
	if !access(t, h.Tester, ui.RoleMenuItemRadio, "中文项目").Checked {
		t.Fatal("current choice mark missing")
	}
	fs = fs[1:]
	fsSig.Set(fs)
	h.Frame()
	h.Frame()
	access(t, h.Tester, ui.RoleMenuItem, "Run status")
	if len(values.Peek()) != 1 || changes != 1 || len(filter.Validate(fs, values.Peek())) != 1 {
		t.Fatal("removed field changed caller data")
	}
	h.Key(0, ui.KeyEscape)
	readOnly.Set(true)
	h.Frame()
	click(t, h.Tester, ui.RoleButton, "Add filter")
	click(t, h.Tester, ui.RoleMenuItem, "Unread")
	if !access(t, h.Tester, ui.RoleMenuItemRadio, "Yes").Disabled {
		t.Fatal("read-only selection enabled")
	}
	h.Key(0, ui.KeyEnter)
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
	values := ui.NewSignalFunc([]filter.Condition(nil), nil)
	h := testkit.New(t, func() {
		filter.Editor(&state, values, fields(), filter.Options{MenuStyle: filter.ClickMenu, OnChange: func(v []filter.Condition) { values.Set(v) }})
	}, testkit.WithSize(900, 700))
	h.SetLocale("en")
	click(t, h.Tester, ui.RoleButton, "Add filter")
	a := access(t, h.Tester, ui.RoleMenuItem, "Project")
	h.MoveTo(ui.Point{X: a.Bounds.X + 40, Y: a.Bounds.Y + 16})
	h.Advance(time.Second)
	access(t, h.Tester, ui.RoleMenuItem, "Unread")
	absent(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
	click(t, h.Tester, ui.RoleMenuItem, "Project")
	access(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
	if len(values.Peek()) != 0 {
		t.Fatal("field entry emitted")
	}
}

func TestCascadingHoverKeepsParentAndPointerRoute(t *testing.T) {
	var state filter.State
	values := ui.NewSignalFunc([]filter.Condition(nil), nil)
	changes := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(600)).Children(func() {
			filter.Editor(&state, values, fields(), filter.Options{MenuStyle: filter.CascadingMenu, OnChange: func(v []filter.Condition) { values.Set(v); changes++ }})
		})
	}, testkit.WithSize(1100, 800))
	h.SetLocale("en")
	click(t, h.Tester, ui.RoleMenuButton, "Add filter")
	a := access(t, h.Tester, ui.RoleMenuItem, "Project")
	h.MoveTo(ui.Point{X: a.Bounds.X + 50, Y: a.Bounds.Y + 16})
	h.Advance(time.Second)
	parent := access(t, h.Tester, ui.RoleMenu, "Add filter")
	child := access(t, h.Tester, ui.RoleMenu, "Project")
	access(t, h.Tester, ui.RoleMenuItem, "Unread")
	first := access(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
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
		h.MoveTo(ui.Point{X: startX + (endX-startX)*float32(i)/12, Y: y})
		h.Advance(12 * time.Millisecond)
	}
	v := access(t, h.Tester, ui.RoleMenuItemRadio, "中文项目")
	h.MoveTo(ui.Point{X: v.Bounds.X + 40, Y: v.Bounds.Y + 16})
	h.Advance(time.Second)
	access(t, h.Tester, ui.RoleMenuItem, "Project")
	if changes != 0 {
		t.Fatal("moving into child committed")
	}
	click(t, h.Tester, ui.RoleMenuItemRadio, "中文项目")
	cur := values.Peek()
	if changes != 1 || len(cur) != 1 || cur[0].Values[0] != "p3" {
		t.Fatalf("leaf selection %#v changes %d", cur, changes)
	}
	absent(t, h.Tester, ui.RoleMenu, "Add filter")
	if !h.Focused("Add filter") {
		t.Fatal("selection focus return")
	}
	click(t, h.Tester, ui.RoleMenuButton, "Add filter")
	a = access(t, h.Tester, ui.RoleMenuItem, "Project")
	h.MoveTo(ui.Point{X: a.Bounds.X + 40, Y: a.Bounds.Y + 16})
	h.Advance(time.Second)
	if !access(t, h.Tester, ui.RoleMenuItemRadio, "中文项目").Checked {
		t.Fatal("current choice missing")
	}
	click(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
	cur = values.Peek()
	if changes != 2 || len(cur) != 1 || cur[0].ID != "project" || cur[0].Values[0] != "p1" {
		t.Fatal("cascade replacement contract")
	}
}

func TestCascadingKeyboardInvalidOptionsAndOwnership(t *testing.T) {
	var state filter.State
	values := ui.NewSignalFunc([]filter.Condition(nil), nil)
	fs := fields()
	fsSig := ui.NewSignalFunc(fs, nil)
	changes := 0
	h := testkit.New(t, func() {
		filter.Editor(&state, values, fsSig, filter.Options{
			MenuStyle: filter.CascadingMenu,
			OnChange:  func(v []filter.Condition) { values.Set(v); changes++ },
		})
	}, testkit.WithSize(1000, 800))
	h.SetLocale("en")
	click(t, h.Tester, ui.RoleMenuButton, "Add filter")
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyRight)
	access(t, h.Tester, ui.RoleMenuItemRadio, "Running")
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	if len(values.Peek()) != 1 || values.Peek()[0].Values[0] != "idle" {
		t.Fatalf("disabled skip %#v", values.Peek())
	}
	click(t, h.Tester, ui.RoleMenuButton, "Add filter")
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeyRight)
	h.Key(0, ui.KeyEscape)
	absent(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
	access(t, h.Tester, ui.RoleMenuItem, "Project")
	h.Key(0, ui.KeyRight)
	access(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
	state.Dismiss()
	h.Frame()
	h.Advance(time.Second)
	absent(t, h.Tester, ui.RoleMenu, "Add filter")
	if changes != 1 {
		t.Fatal("navigation/replacement emitted")
	}
	click(t, h.Tester, ui.RoleMenuButton, "Add filter")
	a := access(t, h.Tester, ui.RoleMenuItem, "Project")
	h.MoveTo(ui.Point{X: a.Bounds.X + 40, Y: a.Bounds.Y + 16})
	h.Advance(time.Second)
	fs = fs[1:]
	fsSig.Set(fs)
	h.Frame()
	h.Advance(time.Second)
	absent(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
	access(t, h.Tester, ui.RoleMenuItem, "Unread")
}

func TestCascadingEdgeFlipAndNarrowFallback(t *testing.T) {
	t.Run("flip", func(t *testing.T) {
		var state filter.State
		h := testkit.New(t, func() {
			ui.Row().Children(func() {
				ui.Box().Style(s.Width(700))
				ui.Column().Style(s.Width(320)).Children(func() {
					filter.Editor(&state, []filter.Condition(nil), fields(), filter.Options{MenuStyle: filter.CascadingMenu, Stacked: true, OnChange: func([]filter.Condition) {}})
				})
			})
		}, testkit.WithSize(1100, 800))
		h.SetLocale("en")
		click(t, h.Tester, ui.RoleMenuButton, "Add filter")
		a := access(t, h.Tester, ui.RoleMenuItem, "Project")
		h.MoveTo(ui.Point{X: a.Bounds.X + 40, Y: a.Bounds.Y + 16})
		h.Advance(time.Second)
		parent := access(t, h.Tester, ui.RoleMenu, "Add filter")
		child := access(t, h.Tester, ui.RoleMenu, "Project")
		if child.Bounds.X < 0 || child.Bounds.X+child.Bounds.W > 1100 || child.Bounds.X+child.Bounds.W > parent.Bounds.X+1 {
			t.Fatalf("edge submenu overlap/overflow: parent %+v child %+v", parent.Bounds, child.Bounds)
		}
	})
	t.Run("narrow", func(t *testing.T) {
		var state filter.State
		values := ui.NewSignalFunc([]filter.Condition(nil), nil)
		h := testkit.New(t, func() {
			filter.Editor(&state, values, fields(), filter.Options{MenuStyle: filter.CascadingMenu, OnChange: func(v []filter.Condition) { values.Set(v) }})
		}, testkit.WithSize(390, 800))
		h.SetLocale("en")
		click(t, h.Tester, ui.RoleButton, "Add filter")
		a := access(t, h.Tester, ui.RoleMenuItem, "Project")
		h.MoveTo(ui.Point{X: a.Bounds.X + 40, Y: a.Bounds.Y + 16})
		h.Advance(time.Second)
		access(t, h.Tester, ui.RoleMenuItem, "Project")
		absent(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
		click(t, h.Tester, ui.RoleMenuItem, "Project")
		click(t, h.Tester, ui.RoleMenuItemRadio, "中文项目")
		if len(values.Peek()) != 1 {
			t.Fatal("narrow click fallback")
		}
		h.Resize(700, 800)
		h.Advance(time.Second)
		click(t, h.Tester, ui.RoleButton, "Add filter")
		a = access(t, h.Tester, ui.RoleMenuItem, "Project")
		h.MoveTo(ui.Point{X: a.Bounds.X + 40, Y: a.Bounds.Y + 16})
		h.Advance(time.Second)
		absent(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
	})
}

func TestCascadingResizeAndIndependentClickInstance(t *testing.T) {
	var states [2]filter.State
	values := [2]*ui.Signal[[]filter.Condition]{
		ui.NewSignalFunc([]filter.Condition(nil), nil),
		ui.NewSignalFunc([]filter.Condition(nil), nil),
	}
	changes := [2]int{}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(600), s.Gap(24)).Children(func() {
			for i := range states {
				idx := i
				style := filter.ClickMenu
				if idx == 1 {
					style = filter.CascadingMenu
				}
				filter.Editor(&states[idx], values[idx], fields(), filter.Options{
					MenuStyle: style,
					Labels:    filter.Labels{Add: prop.Str([]string{"Click filters", "Cascade filters"}[idx])},
					OnChange:  func(v []filter.Condition) { values[idx].Set(v); changes[idx]++ },
				})
			}
		})
	}, testkit.WithSize(1100, 900))
	h.SetLocale("en")
	click(t, h.Tester, ui.RoleMenuButton, "Cascade filters")
	a := access(t, h.Tester, ui.RoleMenuItem, "Project")
	h.MoveTo(ui.Point{X: a.Bounds.X + 40, Y: a.Bounds.Y + 16})
	h.Advance(time.Second)
	access(t, h.Tester, ui.RoleMenuItemRadio, "中文项目")
	h.Resize(390, 900)
	h.Advance(time.Second)
	absent(t, h.Tester, ui.RoleMenuItemRadio, "中文项目")
	access(t, h.Tester, ui.RoleButton, "Cascade filters")
	if changes[0] != 0 || changes[1] != 0 {
		t.Fatal("resize emitted")
	}
	h.Resize(1100, 900)
	h.Advance(time.Second)
	click(t, h.Tester, ui.RoleMenuButton, "Cascade filters")
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeyRight)
	click(t, h.Tester, ui.RoleMenuItemRadio, "中文项目")
	if len(values[0].Peek()) != 0 || len(values[1].Peek()) != 1 || changes[1] != 1 {
		t.Fatal("cross-instance cascade mutation")
	}
	click(t, h.Tester, ui.RoleButton, "Click filters")
	a = access(t, h.Tester, ui.RoleMenuItem, "Unread")
	h.MoveTo(ui.Point{X: a.Bounds.X + 40, Y: a.Bounds.Y + 16})
	h.Advance(time.Second)
	absent(t, h.Tester, ui.RoleMenuItemRadio, "Yes")
	click(t, h.Tester, ui.RoleMenuItem, "Unread")
	click(t, h.Tester, ui.RoleMenuItemRadio, "Yes")
	if len(values[0].Peek()) != 1 || values[0].Peek()[0].Field != "unread" || values[1].Peek()[0].Field != "project" || changes != [2]int{1, 1} {
		t.Fatalf("instance ownership %#v %v", [2][]filter.Condition{values[0].Peek(), values[1].Peek()}, changes)
	}
}

func TestCascadeOptionIDsAreScopedToTheirField(t *testing.T) {
	fs := []filter.Field{
		{ID: "unread", Label: "Unread", Kind: filter.Choice, Operators: []filter.Operator{{ID: "eq"}}, Options: []filter.Option{{ID: "true", Label: "Yes"}, {ID: "false", Label: "No"}}},
		{ID: "pinned", Label: "Pinned", Kind: filter.Choice, Operators: []filter.Operator{{ID: "eq"}}, Options: []filter.Option{{ID: "true", Label: "Yes"}, {ID: "false", Label: "No"}}},
	}
	var state filter.State
	values := ui.NewSignalFunc([]filter.Condition{
		{ID: "a", Field: "unread", Operator: "eq", Values: []string{"true"}},
		{ID: "b", Field: "pinned", Operator: "eq", Values: []string{"false"}},
	}, nil)
	h := testkit.New(t, func() {
		filter.Editor(&state, values, fs, filter.Options{MenuStyle: filter.CascadingMenu, OnChange: func(v []filter.Condition) { values.Set(v) }})
	}, testkit.WithSize(1100, 800))
	h.SetLocale("en")
	click(t, h.Tester, ui.RoleMenuButton, "Add filter")
	a := access(t, h.Tester, ui.RoleMenuItem, "Unread")
	h.MoveTo(ui.Point{X: a.Bounds.X + 40, Y: a.Bounds.Y + 16})
	h.Advance(time.Second)
	if !access(t, h.Tester, ui.RoleMenuItemRadio, "Yes").Checked {
		t.Fatal("Unread choice")
	}
	a = access(t, h.Tester, ui.RoleMenuItem, "Pinned")
	h.MoveTo(ui.Point{X: a.Bounds.X + 40, Y: a.Bounds.Y + 16})
	h.Advance(time.Second)
	if !access(t, h.Tester, ui.RoleMenuItemRadio, "No").Checked {
		t.Fatal("Pinned choice reused another field")
	}
	click(t, h.Tester, ui.RoleMenuItemRadio, "Yes")
	cur := values.Peek()
	if len(cur) != 2 || cur[0].ID != "a" || cur[0].Values[0] != "true" || cur[1].ID != "b" || cur[1].Values[0] != "true" {
		t.Fatalf("field ownership %#v", cur)
	}
}

func TestClickMenuKeyboardBackFromEmptyOptions(t *testing.T) {
	fs := fields()
	fsSig := ui.NewSignalFunc(fs, nil)
	var state filter.State
	values := ui.NewSignalFunc([]filter.Condition(nil), nil)
	enter := 0
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEnter, func() { enter++ })
		filter.Editor(&state, values, fsSig, filter.Options{OnChange: func(v []filter.Condition) { values.Set(v) }})
	}, testkit.WithSize(900, 800))
	h.SetLocale("en")
	click(t, h.Tester, ui.RoleButton, "Add filter")
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeyRight)
	access(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
	fs[0].Options = nil
	fsSig.Set(fs)
	h.Frame()
	h.Advance(time.Second)
	absent(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
	h.Key(0, ui.KeyEnter)
	if enter != 0 {
		t.Fatal("empty value list passed Enter to the window")
	}
	h.Key(0, ui.KeyLeft)
	access(t, h.Tester, ui.RoleMenuItem, "Project")
	if len(values.Peek()) != 0 {
		t.Fatal("option refresh emitted a selection")
	}
}

func TestCascadeKeyboardContinuesAfterFieldRemoval(t *testing.T) {
	fs := fields()
	fsSig := ui.NewSignalFunc(fs, nil)
	var state filter.State
	values := ui.NewSignalFunc([]filter.Condition(nil), nil)
	h := testkit.New(t, func() {
		filter.Editor(&state, values, fsSig, filter.Options{MenuStyle: filter.CascadingMenu, OnChange: func(v []filter.Condition) { values.Set(v) }})
	}, testkit.WithSize(1000, 800))
	h.SetLocale("en")
	click(t, h.Tester, ui.RoleMenuButton, "Add filter")
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeyRight)
	access(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
	fs = fs[1:]
	fsSig.Set(fs)
	h.Frame()
	h.Advance(time.Second)
	absent(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeyRight)
	access(t, h.Tester, ui.RoleMenuItemRadio, "Running")
	if len(values.Peek()) != 0 {
		t.Fatal("field refresh emitted a selection")
	}
}

func TestClickMenuClosesWhenDisabled(t *testing.T) {
	for _, change := range []string{"disabled", "ancestor disabled", "no fields"} {
		t.Run(change, func(t *testing.T) {
			var state filter.State
			fsSig := ui.NewSignalFunc(fields(), nil)
			disabled := ui.NewSignal(false)
			ancestorDisabled := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill)).Disabled(ancestorDisabled).Children(func() {
					filter.Editor(&state, []filter.Condition(nil), fsSig, filter.Options{
						OnChange: func([]filter.Condition) { t.Fatal("dismissal emitted a selection") },
					}).Disabled(disabled)
				})
			}, testkit.WithSize(900, 800))
			h.SetLocale("en")
			click(t, h.Tester, ui.RoleButton, "Add filter")
			click(t, h.Tester, ui.RoleMenuItem, "Project")
			value := access(t, h.Tester, ui.RoleMenuItemRadio, "中文项目").Bounds
			switch change {
			case "disabled":
				disabled.Set(true)
			case "ancestor disabled":
				ancestorDisabled.Set(true)
			default:
				fsSig.Set(nil)
			}
			h.Frame()
			h.Advance(time.Second)
			add := access(t, h.Tester, ui.RoleButton, "Add filter")
			if !add.Disabled || add.Expanded {
				t.Fatalf("unavailable trigger reports disabled=%t expanded=%t", add.Disabled, add.Expanded)
			}
			absent(t, h.Tester, ui.RoleDialog, "Add filter")
			h.ClickAt(ui.Point{X: value.X + value.W/2, Y: value.Y + value.H/2})
			h.Key(0, ui.KeyEnter)
			absent(t, h.Tester, ui.RoleDialog, "Add filter")
			disabled.Set(false)
			ancestorDisabled.Set(false)
			fsSig.Set(fields())
			h.Frame()
			absent(t, h.Tester, ui.RoleDialog, "Add filter")
		})
	}
}

func TestRemovalFocusSurvivesDuplicateConditionIDs(t *testing.T) {
	var state filter.State
	values := ui.NewSignalFunc([]filter.Condition{
		{ID: "duplicate", Field: "project", Operator: "eq", Values: []string{"p1"}},
		{ID: "duplicate", Field: "status", Operator: "in", Values: []string{"running"}},
		{ID: "duplicate", Field: "unread", Operator: "eq", Values: []string{"true"}},
	}, nil)
	h := testkit.New(t, func() {
		filter.Editor(&state, values, fields(), filter.Options{OnChange: func(v []filter.Condition) { values.Set(v) }})
	}, testkit.WithSize(900, 800))
	h.SetLocale("en")
	click(t, h.Tester, ui.RoleButton, "Remove Run status: Running")
	cur := values.Peek()
	if len(cur) != 2 || cur[0].Field != "project" || cur[1].Field != "unread" || !h.Focused("Remove Unread: Yes") {
		t.Fatalf("removing the middle duplicate: %+v, next focused = %t", cur, h.Focused("Remove Unread: Yes"))
	}
	click(t, h.Tester, ui.RoleButton, "Remove Project: Atlas")
	if !h.Focused("Remove Unread: Yes") {
		t.Fatal("removal did not move focus to the surviving condition")
	}
}

func TestClickMenuKeyboardKeepsOptionIdentityAfterReorder(t *testing.T) {
	fs := fields()
	fsSig := ui.NewSignalFunc(fs, nil)
	var state filter.State
	values := ui.NewSignalFunc([]filter.Condition(nil), nil)
	h := testkit.New(t, func() {
		filter.Editor(&state, values, fsSig, filter.Options{OnChange: func(v []filter.Condition) { values.Set(v) }})
	}, testkit.WithSize(900, 800))
	h.SetLocale("en")
	click(t, h.Tester, ui.RoleButton, "Add filter")
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeyRight)
	h.Key(0, ui.KeyEnd)
	opts := fs[0].Options
	opts[0], opts[2] = opts[2], opts[0]
	fsSig.Set(fs)
	h.Frame()
	h.Advance(time.Second)
	h.Key(0, ui.KeyEnter)
	cur := values.Peek()
	if len(cur) != 1 || cur[0].Values[0] != "p3" {
		t.Fatalf("reordered choices changed the active ID: %+v", cur)
	}
}

func TestAddingFilterPreservesMultipleValues(t *testing.T) {
	var state filter.State
	fs := append(fields(), filter.Field{
		ID: "many", Label: "Tags", Kind: filter.Multiple,
		Operators: []filter.Operator{{ID: "in", Label: "in"}},
		Options:   []filter.Option{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}},
	})
	values := ui.NewSignalFunc([]filter.Condition{{ID: "tags", Field: "many", Operator: "in", Values: []string{"a", "b"}}}, nil)
	var updated []filter.Condition
	h := testkit.New(t, func() {
		filter.Editor(&state, values, fs, filter.Options{MenuStyle: filter.ClickMenu, OnChange: func(next []filter.Condition) { updated = next }})
	}, testkit.WithSize(1000, 800))
	h.SetLocale("en")
	pick(t, h.Tester, "Project", "中文项目")
	if len(updated) != 2 || updated[0].ID != "tags" || !slices.Equal(updated[0].Values, []string{"a", "b"}) || updated[1].Field != "project" {
		t.Fatalf("updated filters = %+v", updated)
	}
}

func TestEditorEmitsDetachedSnapshotAndUsesHostAdoption(t *testing.T) {
	for _, variant := range []struct {
		name  string
		style filter.MenuStyle
		role  ui.AccessRole
	}{
		{"click", filter.ClickMenu, ui.RoleButton},
		{"cascade", filter.CascadingMenu, ui.RoleMenuButton},
	} {
		t.Run(variant.name, func(t *testing.T) {
			var state filter.State
			original := []filter.Condition{{ID: "keep", Field: "status", Operator: "in", Values: []string{"running"}}}
			values := ui.NewSignalFunc(original, nil)
			changes := 0
			h := testkit.New(t, func() {
				filter.Editor(&state, values, fields(), filter.Options{MenuStyle: variant.style, OnChange: func(next []filter.Condition) {
					changes++
					if changes == 1 {
						if len(next) != 2 || next[1].Field != "project" || next[1].Values[0] != "p3" {
							t.Fatalf("unexpected full snapshot: %+v", next)
						}
						next[0].Values[0] = "idle"
						next[0].ID = "adopted"
					}
					values.Set(next)
				}})
			}, testkit.WithSize(1000, 800))
			h.SetLocale("en")
			click(t, h.Tester, variant.role, "Add filter")
			h.Key(0, ui.KeyHome)
			h.Key(0, ui.KeyRight)
			click(t, h.Tester, ui.RoleMenuItemRadio, "中文项目")
			if original[0].ID != "keep" || original[0].Values[0] != "running" {
				t.Fatalf("host adoption mutated original data: %+v", original)
			}
			click(t, h.Tester, ui.RoleButton, "Remove Project: 中文项目")
			cur := values.Peek()
			if changes != 2 || len(cur) != 1 || cur[0].ID != "adopted" || cur[0].Values[0] != "idle" {
				t.Fatalf("removal lost host-adopted data: %+v, changes=%d", cur, changes)
			}
		})
	}
}

func TestRemoveFocusAcrossFieldRefresh(t *testing.T) {
	fs := fields()
	fsSig := ui.NewSignalFunc(fs, nil)
	var state filter.State
	values := ui.NewSignalFunc([]filter.Condition{{ID: "keep", Field: "project", Operator: "eq", Values: []string{"p1"}}}, nil)
	h := testkit.New(t, func() {
		filter.Editor(&state, values, fsSig, filter.Options{OnChange: func(next []filter.Condition) { values.Set(next) }})
	}, testkit.WithSize(640, 480))
	h.SetLocale("en")
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyTab)
	if !h.Focused("Remove Project: Atlas") {
		t.Fatal("remove button did not receive focus")
	}
	fs[0].Options[0].Disabled = true
	fsSig.Set(fs)
	h.Frame()
	if !h.Focused("Remove Project: Atlas · Value unavailable") {
		t.Fatal("gaining an attention icon lost remove focus")
	}
	fs[0].Options[0].Disabled = false
	fsSig.Set(fs)
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if len(values.Peek()) != 0 {
		t.Fatal("remove action lost its keyboard owner")
	}
}

func TestRTLFilterNavigationAndTabPriority(t *testing.T) {
	for _, v := range []struct {
		name  string
		style filter.MenuStyle
		role  ui.AccessRole
	}{
		{"click", filter.ClickMenu, ui.RoleButton},
		{"cascade", filter.CascadingMenu, ui.RoleMenuButton},
	} {
		t.Run(v.name, func(t *testing.T) {
			var state filter.State
			changes, tabs := 0, 0
			h := testkit.New(t, func() {
				ui.Shortcut(0, ui.KeyTab, func() { tabs++ })
				filter.Editor(&state, []filter.Condition(nil), fields(), filter.Options{MenuStyle: v.style, OnChange: func([]filter.Condition) { changes++ }})
			}, testkit.WithSize(1000, 650))
			h.SetDirection(ui.RightToLeft)
			h.SetLocale("en")
			click(t, h.Tester, v.role, "Add filter")
			h.Key(0, ui.KeyHome)
			h.Key(0, ui.KeyLeft)
			access(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
			h.Key(0, ui.KeyRight)
			absent(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
			h.Key(0, ui.KeyLeft)
			h.Key(0, ui.KeyTab)
			absent(t, h.Tester, ui.RoleMenuItem, "Project")
			if tabs != 0 || changes != 0 || !h.Focused("Add filter") {
				t.Fatalf("dismissal: host tabs=%d changes=%d focus returned=%v", tabs, changes, h.Focused("Add filter"))
			}
		})
	}
}

func TestUnmountDropsPaintedFilterMenus(t *testing.T) {
	for _, menu := range []struct {
		name          string
		style         filter.MenuStyle
		role, trigger ui.AccessRole
	}{
		{"click", filter.ClickMenu, ui.RoleDialog, ui.RoleButton},
		{"cascade", filter.CascadingMenu, ui.RoleMenu, ui.RoleMenuButton},
	} {
		t.Run(menu.name, func(t *testing.T) {
			var state filter.State
			mounted := ui.NewSignal(true)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(30), s.Background(s.Hex("#ccddee"))).Children(func() {
					ui.Show(mounted, func() {
						filter.Editor(&state, []filter.Condition(nil), fields(), filter.Options{
							MenuStyle: menu.style, OnChange: func([]filter.Condition) {},
						})
					})
				})
			}, testkit.WithSize(960, 480))
			h.SetLocale("en")
			click(t, h.Tester, menu.trigger, "Add filter")
			popup := access(t, h.Tester, menu.role, "Add filter")
			x, y := int(popup.Bounds.X+popup.Bounds.W)-12, int(popup.Bounds.Y)+20
			canvas := h.Image().RGBAAt(959, y)
			if h.Image().RGBAAt(x, y) == canvas {
				t.Fatal("sample misses the painted filter menu")
			}
			mounted.Set(false)
			h.Frame()
			if h.Image().RGBAAt(x, y) != canvas {
				t.Fatal("unmounted filter left its menu painted")
			}
		})
	}
}

func TestFilterHostResetReturnsFocusFromMenu(t *testing.T) {
	var state filter.State
	h := testkit.New(t, func() {
		filter.Editor(&state, []filter.Condition(nil), fields(), filter.Options{
			OnChange: func([]filter.Condition) {},
		})
	}, testkit.WithSize(640, 480))
	h.SetLocale("en")
	click(t, h.Tester, ui.RoleButton, "Add filter")
	access(t, h.Tester, ui.RoleMenuItem, "Project")
	if h.Focused("Add filter") {
		t.Fatal("menu did not take focus")
	}
	state.Dismiss()
	h.Frame()
	absent(t, h.Tester, ui.RoleMenuItem, "Project")
	if !h.Focused("Add filter") {
		t.Fatal("Dismiss lost focus from the closing menu")
	}
}

func TestFilterRemountStartsWithClosedMenu(t *testing.T) {
	for _, tc := range []struct {
		name    string
		style   filter.MenuStyle
		trigger ui.AccessRole
	}{
		{"click", filter.ClickMenu, ui.RoleButton},
		{"cascade", filter.CascadingMenu, ui.RoleMenuButton},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state filter.State
			mounted := ui.NewSignal(true)
			changes := 0
			h := testkit.New(t, func() {
				ui.Show(mounted, func() {
					filter.Editor(&state, []filter.Condition(nil), fields(), filter.Options{
						MenuStyle: tc.style, OnChange: func([]filter.Condition) { changes++ },
					})
				})
			}, testkit.WithSize(960, 480))
			h.SetLocale("en")
			click(t, h.Tester, tc.trigger, "Add filter")
			h.Key(0, ui.KeyHome)
			h.Key(0, ui.KeyRight)
			access(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")

			mounted.Set(false)
			h.Frame()
			mounted.Set(true)
			h.Frame()
			h.Advance(time.Second)
			if a := access(t, h.Tester, tc.trigger, "Add filter"); a.Expanded {
				t.Fatal("remount reopened the retired menu")
			}
			absent(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
			click(t, h.Tester, tc.trigger, "Add filter")
			access(t, h.Tester, ui.RoleMenuItem, "Project")
			if changes != 0 {
				t.Fatalf("navigation or remount emitted %d changes", changes)
			}
		})
	}
}

func TestFilterResizeReturnsFocusToNewTrigger(t *testing.T) {
	for _, tc := range []struct {
		name     string
		from, to float32
		trigger  ui.AccessRole
	}{
		{"click to cascade", 640, 960, ui.RoleButton},
		{"cascade to click", 960, 640, ui.RoleMenuButton},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state filter.State
			h := testkit.New(t, func() {
				filter.Editor(&state, []filter.Condition(nil), fields(), filter.Options{MenuStyle: filter.CascadingMenu})
			}, testkit.WithSize(tc.from, 480))
			h.SetLocale("en")
			click(t, h.Tester, tc.trigger, "Add filter")
			h.Key(0, ui.KeyHome)
			h.Key(0, ui.KeyRight)
			access(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
			h.Resize(tc.to, 480)
			h.Advance(time.Second)
			absent(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
			if !h.Focused("Add filter") {
				t.Fatal("resizing across menu styles lost keyboard focus")
			}
		})
	}
}

func TestFilterWindowHideDismissesOpenMenu(t *testing.T) {
	for _, tc := range []struct {
		name    string
		style   filter.MenuStyle
		trigger ui.AccessRole
	}{
		{"click", filter.ClickMenu, ui.RoleButton},
		{"cascade", filter.CascadingMenu, ui.RoleMenuButton},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state filter.State
			h := testkit.New(t, func() {
				filter.Editor(&state, []filter.Condition(nil), fields(), filter.Options{MenuStyle: tc.style})
			}, testkit.WithSize(960, 480))
			h.SetLocale("en")
			click(t, h.Tester, tc.trigger, "Add filter")
			h.Key(0, ui.KeyHome)
			h.Key(0, ui.KeyRight)
			access(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
			h.SetWindowHidden(true)
			h.SetWindowHidden(false)
			h.Advance(time.Second)
			absent(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
			if a := access(t, h.Tester, tc.trigger, "Add filter"); a.Expanded {
				t.Fatal("menu remained open after the window was hidden")
			}
		})
	}
}

func TestFilterChipToggleReduceMotionMidRunNoGhostExit(t *testing.T) {
	var state filter.State
	conds := ui.NewSignalFunc([]filter.Condition{{Field: "project", Operator: "eq", Values: []string{"p1"}}}, nil)
	h := testkit.New(t, func() {
		filter.Editor(&state, conds, fields(), filter.Options{
			OnChange: func(next []filter.Condition) { conds.Set(next) },
		})
	}, testkit.WithSize(960, 240))
	h.SetLocale("en")
	h.Frame()
	h.Advance(time.Second)

	// Toggle ReduceMotion on while the chip stays mounted: it must override the
	// transition with instant completion rather than leaving an exit ghost.
	h.SetPreferences(ui.Preferences{ReduceMotion: true})
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatal("toggling ReduceMotion=true mid-run scheduled unexpected chip exit animation")
	}
	if !h.HasText("Atlas") {
		t.Fatal("mounted chip disappeared after toggling ReduceMotion=true")
	}

	// Removing the chip while ReduceMotion is true must also finish immediately.
	conds.Set(nil)
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatal("removing chip under ReduceMotion=true scheduled exit animation")
	}
	if h.HasText("Atlas") {
		t.Fatal("removed chip left an exit ghost under ReduceMotion=true")
	}
}

func TestMenuDescribesDuplicateOptions(t *testing.T) {
	for _, menu := range menuVariants {
		t.Run(menu.name, func(t *testing.T) {
			fs := fields()
			fs[0].Options[0].Hint = "North"
			fs[0].Options[1].Hint = "South"
			fs[0].Options[2].Hint = fs[0].Options[2].Label
			h := testkit.New(t, func() {
				filter.Editor(new(filter.State), []filter.Condition(nil), fs, filter.Options{MenuStyle: menu.style, OnChange: func([]filter.Condition) {}})
			}, testkit.WithSize(900, 600))
			h.SetLocale("en")
			click(t, h.Tester, menu.trigger, "Add filter")
			h.Key(0, ui.KeyHome)
			h.Key(0, ui.KeyRight)
			h.Advance(time.Second)
			if a := access(t, h.Tester, ui.RoleMenuItemRadio, fs[0].Options[2].Label); a.Description != "" {
				t.Errorf("repeated label as description: %q", a.Description)
			}
			var got []string
			for _, a := range h.AccessAll() {
				if a.Role == ui.RoleMenuItemRadio && a.Name == "Atlas" {
					got = append(got, a.Description)
				}
			}
			if !slices.Equal(got, []string{"North", "South"}) {
				t.Fatalf("Atlas descriptions = %q", got)
			}
		})
	}
}

func TestFilterMenuHintContrast(t *testing.T) {
	for _, variant := range menuVariants {
		for _, tc := range testkit.DarkMenuAppearances() {
			t.Run(variant.name+"/"+tc.Name, func(t *testing.T) {
				var state filter.State
				opts := fields()
				opts[0].Options[0].Label = "North"
				opts[0].Options[0].Hint = "MMMWWW"
				target := theme.NewAppearance(tc.Opts)
				light := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
				scoped := ui.NewSignal(light.Theme)
				h := testkit.New(t, func() {
					ui.Themed(scoped).Style(s.Size(s.Fill, s.Fill)).Children(func() {
						filter.Editor(&state, []filter.Condition(nil), opts, filter.Options{MenuStyle: variant.style, OnChange: func([]filter.Condition) {}})
					})
				}, testkit.WithMode(theme.AppearanceLight), testkit.WithSize(900, 700), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				click(t, h.Tester, variant.trigger, "Add filter")
				h.Key(0, ui.KeyHome)
				h.Key(0, ui.KeyRight)
				h.Advance(time.Second)
				scoped.Set(target.Theme)
				h.Frame()
				row := access(t, h.Tester, ui.RoleMenuItemRadio, "North").Bounds
				h.MoveTo(row.Center())
				for _, pressed := range []bool{false, true} {
					if pressed {
						h.Press(row.Center(), 0)
					}
					bg := h.Image().RGBAAt(int(row.X+6), int(row.Center().Y))
					tok := target.Tokens()
					if want := tok.MenuRowSurface(false, true, pressed); !testkit.ColorNear(bg, want) {
						t.Errorf("pressed=%v: got %v, want %v", pressed, bg, want)
					}
					h.AssertTextContrast("MMMWWW", bg, theme.ContrastNormalText)
				}
				h.CancelPress()
				scoped.Set(light.Theme)
				h.Frame()
				h.Press(row.Center(), 0)
				bg := h.Image().RGBAAt(int(row.X+6), int(row.Center().Y))
				h.AssertTextContrast("MMMWWW", bg, theme.ContrastNormalText)
				h.CancelPress()
			})
		}
	}
}
