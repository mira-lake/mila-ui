package enveditor_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/enveditor"
)

func pressButton(t *testing.T, tt *ui.Tester, label string) func() {
	t.Helper()
	b, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok || b.Disabled || b.Bounds.W <= 0 || b.Bounds.H <= 0 {
		t.Fatalf("button %q unavailable: %+v", label, b)
	}
	x, y := b.Bounds.X+b.Bounds.W/2, b.Bounds.Y+b.Bounds.H/2
	tt.Press(x, y)
	return func() { tt.Release(x, y) }
}

func TestRemoveAfterHostUpdate(t *testing.T) {
	a := enveditor.Variable{ID: "a", Key: "A", Value: "1"}
	b := enveditor.Variable{ID: "b", Key: "B", Value: "2"}
	c := enveditor.Variable{ID: "c", Key: "C", Value: "3"}
	d := enveditor.Variable{ID: "d", Key: "D", Value: "4"}
	latest := c
	latest.Value = "latest"
	type rows = []enveditor.Variable
	for _, tc := range []struct {
		name        string
		after, want rows
		calls       int
		focus       string
		rebuild     bool
	}{
		{name: "stable", want: rows{a, c}, calls: 1, focus: "Variable name 1"},
		{name: "reordered", after: rows{b, a, c}, want: rows{a, c}, calls: 1, focus: "Variable name 1"},
		{name: "moved to end", after: rows{a, c, b}, want: rows{a, c}, calls: 1, focus: "Variable name 2"},
		{name: "updated sibling", after: rows{a, b, latest}, want: rows{a, latest}, calls: 1, focus: "Variable name 1"},
		{name: "replaced target", after: rows{a, d, c}, want: rows{a, d, c}},
		{name: "replaced sibling", after: rows{d, b, c}, want: rows{d, c}, calls: 1, focus: "Variable name 1"},
		{name: "rebuilt reorder", after: rows{b, a, c}, want: rows{b, a, c}, rebuild: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, tt := setup()
			f.env = false
			f.values = rows{a, b, c}
			f.onChange = func([]enveditor.Variable) { t.Fatal("used the callback from the press") }
			tt.Frame()
			release := pressButton(t, tt, "Remove: Variable name 2")
			f.onChange = func(next []enveditor.Variable) {
				f.changes++
				f.values = next
			}
			if tc.after != nil {
				f.afterEditor = func() { copy(f.values, tc.after) }
			}
			if tc.rebuild {
				tt.Frame()
				tt.Frame()
			}
			release()
			if f.changes != tc.calls || !slices.Equal(f.values, tc.want) {
				t.Fatalf("%d changes, rows %+v; want %d, %+v", f.changes, f.values, tc.calls, tc.want)
			}
			if tc.focus != "" && !tt.Focused(tc.focus) {
				t.Fatalf("adopted removal did not focus %q", tc.focus)
			}
		})
	}
}

func TestInvalidIDsDuringRemovalCanBeRepaired(t *testing.T) {
	for _, id := range []string{"", "a"} {
		t.Run("id="+id, func(t *testing.T) {
			f, tt := setup()
			// The invalid identity belongs to a sibling of the removal target.
			f.values = append(f.values, enveditor.Variable{ID: "c"})
			tt.Frame()
			release := pressButton(t, tt, "Remove: Variable name 2")
			f.afterEditor = func() { f.values[2].ID = id }
			release()
			if f.changes != 0 || len(f.values) != 3 || f.values[2].ID != id {
				t.Fatalf("ambiguous list emitted a removal: %+v (%d changes)", f.values, f.changes)
			}
			if add, ok := tt.Access("Add variable"); !ok || !add.Disabled {
				t.Fatal("invalid identities did not disable the editor")
			}
			f.values[2].ID = "c"
			tt.Frame()
			click(t, tt, "Remove: Variable name 2")
			if f.changes != 1 || len(f.values) != 2 || f.values[0].ID != "a" || f.values[1].ID != "c" {
				t.Fatalf("repaired list could not remove the target: %+v", f.values)
			}
		})
	}
}

func TestNativeEditPreservesHostFields(t *testing.T) {
	for _, field := range []string{"Variable name 2", "Variable value 2"} {
		t.Run(field, func(t *testing.T) {
			f, tt := setup()
			f.env = false
			tt.Frame()
			click(t, tt, field)
			tt.Key(ui.Ctrl, ui.KeyA)
			sibling := enveditor.Variable{ID: "a", Key: "UPDATED", Value: "latest"}
			target := enveditor.Variable{ID: "b", Key: "NEW_KEY", Value: "new value"}
			f.afterEditor = func() { f.values[0], f.values[1] = target, sibling }
			tt.Type("typed")
			if field == "Variable name 2" {
				target.Key = "typed"
			} else {
				target.Value = "typed"
			}
			want := []enveditor.Variable{target, sibling}
			if f.changes != 1 || !slices.Equal(f.values, want) {
				t.Fatalf("%d changes, rows %+v; want one edit yielding %+v", f.changes, f.values, want)
			}
		})
	}
}

func TestAppendUsesCurrentHostRows(t *testing.T) {
	for _, action := range []string{"Add variable", "Import variables"} {
		t.Run(action, func(t *testing.T) {
			f, tt := setup()
			var added enveditor.Variable
			if action == "Import variables" {
				click(t, tt, "Paste .env")
				tt.Type("EXTRA=imported")
				added.Key, added.Value = "EXTRA", "imported"
			}
			release := pressButton(t, tt, action)
			first := enveditor.Variable{ID: "variable-1", Key: "NEW", Value: "latest"}
			existing := []enveditor.Variable{first, f.values[1]}
			f.afterEditor = func() { f.values[0] = first }
			release()
			if f.changes != 1 || len(f.values) != 3 || !slices.Equal(f.values[:2], existing) {
				t.Fatalf("append changed existing rows: %+v (%d changes)", f.values, f.changes)
			}
			got := f.values[2]
			if got.ID == "" || got.ID == first.ID || got.ID == existing[1].ID || got.Key != added.Key || got.Value != added.Value {
				t.Fatalf("invalid appended row: %+v", got)
			}
		})
	}
}

func TestImportChecksCurrentHostNames(t *testing.T) {
	f, tt := setup()
	click(t, tt, "Paste .env")
	tt.Type("EXTRA=value")
	release := pressButton(t, tt, "Import variables")
	f.afterEditor = func() { f.values[0].Key = "EXTRA" }
	release()
	draft, ok := tt.AccessByRole(ui.RoleTextField, "Paste a .env file")
	if f.changes != 0 || len(f.values) != 2 || f.values[0].Key != "EXTRA" ||
		!ok || !draft.Focused || !draft.Invalid || draft.Value != "EXTRA=value" {
		t.Fatalf("import conflict: %+v, draft %+v, %d changes", f.values, draft, f.changes)
	}
}
