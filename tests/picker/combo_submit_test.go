package picker_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
)

type comboSubmitTest struct {
	*testkit.Harness
	query        *ui.Signal[string]
	value        *ui.Signal[string]
	queryBinding *ui.Signal[*ui.Signal[string]]
	ids          *ui.Signal[[]string]
	changes      int
	disabled     *ui.Signal[bool]
	onEnter      func()
}

func newComboSubmitTest(t *testing.T, kind string) *comboSubmitTest {
	t.Helper()
	f := &comboSubmitTest{
		query:    ui.NewSignal(""),
		value:    ui.NewSignal(""),
		ids:      ui.NewSignalFunc([]string(nil), slices.Equal),
		disabled: ui.NewSignal(false),
	}
	f.queryBinding = ui.NewSignal(f.query)
	choices := []picker.SelectOption{
		{ID: "alpha", Label: "Alpha"},
		{ID: "legacy", Label: "Beta Legacy", Disabled: true},
		{ID: "beta", Label: "Beta"},
		{ID: "plus", Label: "Beta Plus"},
	}
	var options []picker.SearchOption
	for _, choice := range choices {
		options = append(options, picker.SearchOption{ID: choice.ID, Label: choice.Label})
	}
	blocked := map[string]string{"legacy": "Unavailable"}
	f.Harness = testkit.New(t, func() {
		ui.Column().
			Style(s.Size(s.Fill, s.Fill), s.Padding(24)).
			Disabled(f.disabled).
			ObserveInput(func(ev ui.InputEvent) {
				if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyEnter && f.onEnter != nil {
					f.onEnter()
				}
			}).
			Children(func() {
				o := picker.SelectOptions{
					Label:     "Choice",
					Query:     f.query,
					QueryFunc: f.queryBinding.Get,
					OnChange:  func() { f.changes++ },
				}
				switch kind {
				case "Select":
					picker.Select(f.value, choices, o)
				case "MultiSelect":
					picker.MultiSelect(f.ids, choices, picker.MultiSelectOptions{SelectOptions: o})
				case "SearchSelect":
					picker.SearchSelect(f.query, f.value, options, picker.SearchOptions{
						Label:         o.Label,
						BlockedReason: blocked,
						QueryFunc:     f.queryBinding.Get,
						OnSelect: func(id string) {
							f.value.Set(id)
							f.changes++
						},
					})
				}
			})
	}, testkit.WithSize(560, 420))
	pickerClickRole(t, f.Tester, ui.RoleComboBox, "Choice")
	return f
}

func TestComboChoiceAfterAncestorDisables(t *testing.T) {
	for _, kind := range []string{"Select", "MultiSelect", "SearchSelect"} {
		for _, action := range []string{"release", "Enter"} {
			t.Run(kind+"/"+action, func(t *testing.T) {
				f := newComboSubmitTest(t, kind)
				f.Type("Be")
				if action == "release" {
					row, ok := f.AccessByRole(ui.RoleListItem, "Beta")
					if !ok {
						t.Fatal("missing filtered candidate")
					}
					p := ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2}
					f.Press(p, 0)
					f.disabled.Set(true)
					f.Release(p)
				} else {
					f.disabled.Set(true)
					f.Key(0, ui.KeyEnter)
				}
				f.checkSelection(t)
				if field, ok := f.AccessByRole(ui.RoleComboBox, "Choice"); !ok || field.Expanded {
					t.Fatal("disabled combobox kept its candidates open")
				}
			})
		}
	}
}

func (f *comboSubmitTest) candidateEnter(t *testing.T, mods ui.Modifiers) {
	t.Helper()
	f.onEnter = func() {
		f.onEnter = nil
		f.Command("selectAll")
		f.Compose("Be", 2)
	}
	f.Key(mods, ui.KeyEnter)
	if f.onEnter != nil {
		t.Fatal("candidate Enter did not reach the combobox")
	}
}

func (f *comboSubmitTest) check(t *testing.T, query string, open bool, want ...string) {
	t.Helper()
	field, ok := f.AccessByRole(ui.RoleComboBox, "Choice")
	if !ok || !f.Focused("Choice") || field.Expanded != open || f.query.Peek() != query {
		t.Fatalf("focused=%t open=%t query=%q, want focused open=%t query=%q",
			ok && f.Focused("Choice"), field.Expanded, f.query.Peek(), open, query)
	}
	f.checkSelection(t, want...)
}

func (f *comboSubmitTest) checkSelection(t *testing.T, want ...string) {
	t.Helper()
	ids := f.ids.Peek()
	if f.value.Peek() != "" {
		ids = []string{f.value.Peek()}
	}
	if !slices.Equal(ids, want) || f.changes != len(want) {
		t.Fatalf("selection=%q changes=%d, want selection=%q changes=%d", ids, f.changes, want, len(want))
	}
}

func (f *comboSubmitTest) checkChoice(t *testing.T, kind, typed, id string) {
	t.Helper()
	query := ""
	if kind == "SearchSelect" {
		query = typed
	}
	f.check(t, query, kind == "MultiSelect", id)
}

func (f *comboSubmitTest) checkMatches(t *testing.T) {
	t.Helper()
	for _, name := range []string{"Beta", "Beta Plus"} {
		if row, ok := f.AccessByRole(ui.RoleListItem, name); !ok || row.Offscreen {
			t.Fatalf("missing visible candidate %q", name)
		}
	}
	if _, ok := f.AccessByRole(ui.RoleListItem, "Alpha"); ok {
		t.Fatal("unmatched Alpha is still present")
	}
}

func TestComboCandidateCommit(t *testing.T) {
	for _, kind := range []string{"SearchSelect", "MultiSelect", "Select"} {
		for _, tc := range []struct {
			name, query, want string
			rebuild           bool
		}{
			{name: "same frame", query: "Be", want: "beta"},
			{name: "after rebuild", query: "Be", want: "beta", rebuild: true},
			{name: "no match", query: "xyz"},
			{name: "only unavailable match", query: "Legacy"},
		} {
			t.Run(kind+"/"+tc.name, func(t *testing.T) {
				f := newComboSubmitTest(t, kind)
				f.Compose(tc.query, len(tc.query))
				f.Key(ui.Ctrl, ui.KeyEnter)
				f.Type(tc.query)
				if tc.rebuild {
					f.Frame()
					f.check(t, tc.query, true)
				}
				f.Key(0, ui.KeyEnter)
				f.Frame()
				if tc.want == "" {
					f.check(t, tc.query, true)
					return
				}
				f.checkChoice(t, kind, tc.query, tc.want)
			})
		}
	}
}

func TestComboCompositionBetweenFrames(t *testing.T) {
	for _, kind := range []string{"SearchSelect", "MultiSelect", "Select"} {
		for _, key := range []struct {
			name              string
			candidate, submit ui.Modifiers
		}{{"Enter", 0, 0}, {"Shift+Enter", ui.Shift, ui.Shift}, {"Ctrl+Enter", ui.Ctrl, 0}} {
			t.Run(kind+"/"+key.name, func(t *testing.T) {
				f := newComboSubmitTest(t, kind)
				f.Type("Be")
				f.Compose("x", 1)
				f.Key(key.candidate, ui.KeyEnter)
				f.check(t, "Be", true)
				f.checkMatches(t)
				f.Compose("", 0)
				f.Key(key.submit, ui.KeyEnter)
				f.checkChoice(t, kind, "Be", "beta")
			})
		}
	}
}

func TestComboCandidateChordAfterSubmit(t *testing.T) {
	for _, kind := range []string{"SearchSelect", "MultiSelect", "Select"} {
		for _, chord := range []struct {
			name string
			mods ui.Modifiers
		}{{"Ctrl+Enter", ui.Ctrl}, {"Ctrl+Shift+Enter", ui.Ctrl | ui.Shift}} {
			t.Run(kind+"/"+chord.name, func(t *testing.T) {
				f := newComboSubmitTest(t, kind)
				f.Type("Be")
				f.Key(0, ui.KeyDown)
				f.Key(0, ui.KeyEnter)
				f.Compose("x", 1)
				f.Key(chord.mods, ui.KeyEnter)
				f.Compose("", 0)
				f.checkChoice(t, kind, "Be", "plus")
			})
		}
	}
}

func TestComboSubmitAfterCandidateEnter(t *testing.T) {
	for _, kind := range []string{"SearchSelect", "MultiSelect", "Select"} {
		for _, key := range []struct {
			name string
			mods ui.Modifiers
		}{{"Enter", 0}, {"Shift+Enter", ui.Shift}} {
			t.Run(kind+"/"+key.name, func(t *testing.T) {
				f := newComboSubmitTest(t, kind)
				f.Type("Be")
				f.candidateEnter(t, key.mods)
				f.Type("Be")
				f.Key(key.mods, ui.KeyEnter)
				f.checkChoice(t, kind, "Be", "beta")
			})
		}
	}
}

func TestComboRebindDropsPendingDraft(t *testing.T) {
	for _, kind := range []string{"SearchSelect", "MultiSelect", "Select"} {
		t.Run(kind, func(t *testing.T) {
			f := newComboSubmitTest(t, kind)
			replacement := ui.NewSignal("")
			f.Type("Be")
			f.queryBinding.Set(replacement)
			f.Frame()
			f.Key(0, ui.KeyEnter)
			f.checkSelection(t)
			if field, ok := f.AccessByRole(ui.RoleComboBox, "Choice"); !ok || field.Expanded || replacement.Peek() != "" {
				t.Fatalf("rebound field expanded=%t query=%q, want closed with an empty query", ok && field.Expanded, replacement.Peek())
			}
			pickerClickRole(t, f.Tester, ui.RoleComboBox, "Choice")
			f.Type("Al")
			f.Key(0, ui.KeyEnter)
			f.checkSelection(t, "alpha")
		})
	}
}

func TestComboSubmitUsesCurrentFilteredRows(t *testing.T) {
	for _, kind := range []string{"SearchSelect", "MultiSelect", "Select"} {
		t.Run(kind+"/navigate after edit", func(t *testing.T) {
			f := newComboSubmitTest(t, kind)
			f.Type("Be")
			f.Key(0, ui.KeyDown)
			f.Key(0, ui.KeyEnter)
			f.checkChoice(t, kind, "Be", "plus")
		})
		t.Run(kind+"/previously empty", func(t *testing.T) {
			f := newComboSubmitTest(t, kind)
			f.Type("xyz")
			f.Key(ui.Cmd, ui.KeyA)
			f.Type("Be")
			f.Key(0, ui.KeyEnter)
			f.checkChoice(t, kind, "Be", "beta")
		})
	}
}

func TestComboEnterDeliveredDuringPreedit(t *testing.T) {
	for _, kind := range []string{"SearchSelect", "MultiSelect", "Select"} {
		for _, key := range []struct {
			name string
			mods ui.Modifiers
		}{{"Enter", 0}, {"Shift+Enter", ui.Shift}} {
			t.Run(kind+"/"+key.name, func(t *testing.T) {
				f := newComboSubmitTest(t, kind)
				f.Type("B")
				f.onEnter = func() { f.Compose("e", 1) }
				f.Key(key.mods, ui.KeyEnter)
				f.onEnter = nil
				f.checkSelection(t)
				f.Type("e")
				f.check(t, "Be", true)
				f.checkMatches(t)
				f.Key(0, ui.KeyEnter)
				f.checkChoice(t, kind, "Be", "beta")
			})
		}
	}
}

func TestComboNavigationAtFilteredEnd(t *testing.T) {
	for _, kind := range []string{"SearchSelect", "MultiSelect", "Select"} {
		t.Run(kind, func(t *testing.T) {
			f := newComboSubmitTest(t, kind)
			f.Type("Be")
			f.Key(0, ui.KeyDown)
			f.Key(0, ui.KeyDown)
			f.Key(0, ui.KeyEnter)
			f.checkSelection(t, "plus")
		})
	}
}
