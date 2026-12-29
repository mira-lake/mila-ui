package enveditor_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/enveditor"
)

func pressButton(t *testing.T, tt *ui.Tester, label string) func() {
	t.Helper()
	b, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok || b.Disabled || b.Bounds.W <= 0 || b.Bounds.H <= 0 {
		t.Fatalf("button %q unavailable: %+v", label, b)
	}
	x, y := b.Bounds.X+b.Bounds.W/2, b.Bounds.Y+b.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	return func() { tt.Release(ui.Point{X: x, Y: y}) }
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
			f, tt := setup(t)
			f.env = false
			f.values = rows{a, b, c}
			f.onChange = func([]enveditor.Variable) { t.Fatal("used the callback from the press") }
			f.publish()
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
				f.update()
				f.publish()
				tt.Frame()
				f.publish()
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
			f, tt := setup(t)
			// The invalid identity belongs to a sibling of the removal target.
			f.values = append(f.values, enveditor.Variable{ID: "c"})
			f.publish()
			tt.Frame()
			release := pressButton(t, tt, "Remove: Variable name 2")
			f.afterEditor = func() { f.values[2].ID = id }
			release()
			if f.changes != 0 || len(f.values) != 3 || f.values[2].ID != id {
				t.Fatalf("ambiguous list emitted a removal: %+v (%d changes)", f.values, f.changes)
			}
			if add, ok := tt.AccessNamed("Add variable"); !ok || !add.Disabled {
				t.Fatal("invalid identities did not disable the editor")
			}
			f.values[2].ID = "c"
			f.publish()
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
			f, tt := setup(t)
			f.env = false
			f.publish()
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
			f, tt := setup(t)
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
	f, tt := setup(t)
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

func TestImportSuspendsWhenUnavailable(t *testing.T) {
	for _, cause := range []string{"ancestor", "late ancestor", "window"} {
		t.Run(cause, func(t *testing.T) {
			var state enveditor.State
			var rows []enveditor.Variable
			source := ui.NewSignalFunc(rows, nil)
			disabled := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				parent := ui.Column().Disabled(func() bool { return disabled.Get() && cause == "ancestor" }).Children(func() {
					enveditor.Editor(&state, source, enveditor.Options{Environment: true, OnChange: func(next []enveditor.Variable) { rows = next; source.Set(next) }}).
						DrawOver(func(*ui.Painter, ui.Rect) {})
				})
				if cause == "late ancestor" {
					parent.Disabled(disabled)
				}
				ui.Button("Outside")
			}, testkit.WithSize(640, 480)).Tester
			tt.SetLocale("en")
			click(t, tt, "Paste .env")
			tt.Type("NAME=文")
			if cause != "window" {
				disabled.Set(true)
				tt.Frame()
				tt.Frame()
			} else {
				tt.SetWindowHidden(true)
			}
			if _, ok := tt.AccessByRole(ui.RoleTextField, "Paste a .env file"); ok {
				t.Fatal("paste editor remained mounted")
			}
			if cause != "window" {
				click(t, tt, "Outside")
				disabled.Set(false)
				tt.Frame()
				tt.Frame()
			} else {
				tt.SetWindowHidden(false)
			}
			field, ok := tt.AccessByRole(ui.RoleTextField, "Paste a .env file")
			if !ok || field.Value != "NAME=文" || (cause != "window" && !tt.Focused("Outside")) {
				t.Fatalf("restored draft or focus: %+v", field)
			}
			click(t, tt, "Import variables")
			if len(rows) != 1 || rows[0].Key != "NAME" || rows[0].Value != "文" {
				t.Fatalf("restored import: %+v", rows)
			}
		})
	}
}

func TestReplacementEditorRetiresHeldButton(t *testing.T) {
	var first, second enveditor.State
	owner := ui.NewSignal(&first)
	rows := []enveditor.Variable{{ID: "same", Key: "NAME"}}
	source := ui.NewSignalFunc(rows, nil)
	calls := 0
	tt := testkit.New(t, func() {
		ui.DynamicOn(owner.Get, func(st *enveditor.State) {
			enveditor.Editor(st, source, enveditor.Options{Environment: true, OnChange: func(next []enveditor.Variable) { calls++; rows = next; source.Set(next) }})
		})
	}, testkit.WithSize(640, 480)).Tester
	tt.SetLocale("en")
	release := pressButton(t, tt, "Remove: Variable name 1")
	owner.Set(&second)
	release()
	if calls != 0 || len(rows) != 1 {
		t.Fatal("a retired press removed the replacement owner's row")
	}
	click(t, tt, "Remove: Variable name 1")
	if calls != 1 || len(rows) != 0 {
		t.Fatal("the replacement owner did not receive its own press")
	}
}

func TestEditorMixedButtonRelease(t *testing.T) {
	for _, secondary := range []int{1, 2} {
		for _, target := range []string{"Copy .env", "Paste .env", "Remove: Variable name 1", "Add variable"} {
			f, tt := setup(t)
			point := func(name string) ui.Point {
				b, ok := tt.AccessByRole(ui.RoleButton, name)
				if !ok {
					t.Fatal(name)
				}
				return ui.Point{X: b.Bounds.X + b.Bounds.W/2, Y: b.Bounds.Y + b.Bounds.H/2}
			}
			tt.SetClipboard("untouched")
			at := point(target)
			tt.Press(point("Remove: Variable name 2"), 0)
			tt.PressButton(at, secondary, 1)
			tt.Release(at)
			tt.ReleaseButton(at, secondary)
			if f.changes != 0 || tt.Clipboard() != "untouched" || tt.Focused("Paste a .env file") {
				t.Fatalf("button %d stole primary release at %s", secondary, target)
			}
		}
	}
}

func TestEditorSignalBindingsAndDisableLayers(t *testing.T) {
	rows := ui.NewSignalFunc([]enveditor.Variable{{ID: "id", Key: "OLD", Value: "draft"}}, nil)
	ancestorDis, outer := ui.NewSignal(false), ui.NewSignal(false)
	var state enveditor.State
	calls := 0
	h := testkit.New(t, func() {
		ui.Column().Disabled(ancestorDis).Children(func() {
			enveditor.Editor(&state, rows, enveditor.Options{
				OnChange: func(next []enveditor.Variable) { calls++; rows.Set(next) },
			}).Disabled(outer)
		})
	})
	h.SetLocale("en")
	h.AssertBudget("external row update", testkit.Budget{Made: testkit.Zero}, func() {
		rows.Set([]enveditor.Variable{{ID: "id", Key: "NEW", Value: "draft"}})
		h.Frame()
	})
	h.MustClick("Variable name 1")
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("next")
	h.Key(ui.Ctrl, ui.KeyZ)
	if calls != 2 || rows.Peek()[0].Key != "NEW" {
		t.Fatal("key undo did not reach host")
	}
	for _, sig := range []*ui.Signal[bool]{ancestorDis, outer} {
		release := pressButton(t, h.Tester, "Add variable")
		sig.Set(true)
		release()
		if calls != 2 || !h.MustAccessNamed("Add variable").Disabled {
			t.Fatal("disabled editor delivered a held press")
		}
		sig.Set(false)
		h.Frame()
	}
	h.MustClick("Add variable")
	if calls != 3 || !h.Focused("Variable name 2") {
		t.Fatal("enable did not restore editing")
	}
}

func TestEnvEditorDisabledContract(t *testing.T) {
	var rows *ui.Signal[[]enveditor.Variable]
	calls := 0
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			var state enveditor.State
			rows = ui.NewSignalFunc([]enveditor.Variable(nil), nil)
			return enveditor.Editor(&state, rows, enveditor.Options{
				Environment: true,
				OnChange: func(next []enveditor.Variable) {
					calls++
					rows.Set(next)
				},
			})
		},
		ChurnInternal: func(h *testkit.Harness) {
			rows.Set([]enveditor.Variable{{ID: "a", Key: "APP", Value: "churned"}})
			h.Frame()
			rows.Set(nil)
			h.Frame()
		},
		Trigger: func(h *testkit.Harness) {
			if btn, ok := h.AccessByRole(ui.RoleButton, "添加变量"); ok && btn.Bounds.W > 0 && btn.Bounds.H > 0 {
				h.ClickAt(testkit.AccessCenter(btn))
			}
		},
		Fires: func() int { return calls },
	})
}

func TestRejectedEditAndUndoEmitNoDuplicateOnChange(t *testing.T) {
	f, tt := setup(t)
	// First accepted edit to build native undo history.
	click(t, tt, "Variable name 1")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("RENAMED")
	if f.changes != 1 || f.values[0].Key != "RENAMED" {
		t.Fatalf("accepted edit failed: changes=%d rows=%+v", f.changes, f.values)
	}
	// Reject undo: host must see exactly one proposal and field must revert cleanly.
	f.adopt = false
	tt.Key(ui.Ctrl, ui.KeyZ)
	tt.Frame()
	if f.changes != 2 || f.values[0].Key != "RENAMED" {
		t.Fatalf("rejected undo emitted duplicate or mutated host: changes=%d rows=%+v", f.changes, f.values)
	}
	if field, _ := tt.AccessByRole(ui.RoleTextField, "Variable name 1"); field.Value != "RENAMED" {
		t.Fatalf("rejected undo did not restore field buffer: %+v", field)
	}
}

func TestRemovalKeepsHostFocus(t *testing.T) {
	var st enveditor.State
	rows := ui.NewSignalFunc([]enveditor.Variable{
		{ID: "host", Key: "PROXY_HOST"},
		{ID: "port", Key: "PROXY_PORT"},
	}, nil)
	calls, submit := 0, 0
	h := testkit.New(t, func() {
		next := ui.Button("Next").OnClick(func() { submit++ })
		enveditor.Editor(&st, rows, enveditor.Options{
			Environment: true,
			OnChange: func(v []enveditor.Variable) {
				calls++
				if calls == 1 {
					if len(v) != 1 || v[0].ID != "port" {
						t.Fatal(v)
					}
					rows.Set(nil)
					next.Focus()
					if !next.Focused() {
						t.Fatal("host focus failed")
					}
					return
				}
				rows.Set(v)
			},
		})
	}, testkit.WithSize(680, 700))
	h.SetLocale("en")
	h.MustClick("Remove: Variable name 1")
	if !h.Focused("Next") {
		t.Errorf("Next lost focus, Add=%v",
			h.Focused("Add variable"))
	}
	h.Key(0, ui.KeyEnter)
	if calls != 1 || submit != 1 || len(rows.Peek()) != 0 {
		t.Fatalf("calls=%d submit=%d rows=%d",
			calls, submit, len(rows.Peek()))
	}
}
