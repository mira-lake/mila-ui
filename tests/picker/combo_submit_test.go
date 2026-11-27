package picker_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/picker"
)

type comboSubmitTest struct {
	*ui.Tester
	query, value string
	ids          []string
	changes      int
	disabled     bool
	events       []func()
	onEnter      func()
}

func newComboSubmitTest(t *testing.T, kind string) *comboSubmitTest {
	t.Helper()
	f := &comboSubmitTest{}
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
	builds := 0
	f.Tester = ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Column(c).Fill().Padding(24).ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyEnter && f.onEnter != nil {
				f.onEnter()
			}
		}).Children(func() {
			o := picker.SelectOptions{Label: "Choice", Query: &f.query, OnChange: func() { f.changes++ }}
			switch kind {
			case "Select":
				picker.Select(c, &f.value, choices, o)
			case "MultiSelect":
				picker.MultiSelect(c, &f.ids, choices, picker.MultiSelectOptions{SelectOptions: o})
			case "SearchSelect":
				if _, id, ok := picker.SearchSelect(c, &f.query, f.value, options, picker.SearchOptions{Label: o.Label, BlockedReason: blocked}); ok {
					f.value = id
					f.changes++
				}
			}
		}).Disabled(f.disabled)
		// Clipboard completions dispatch queued input after this build, before the next.
		frame := builds
		for _, event := range f.events {
			c.WriteClipboardThen("", func(error) {
				if builds != frame {
					t.Fatal("unexpected build between input events")
				}
				event()
			})
		}
		f.events = nil
	}, 560, 420)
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
					role := ui.RoleOption
					if kind == "SearchSelect" {
						role = ui.RoleListItem
					}
					row, ok := f.AccessByRole(role, "Beta")
					if !ok {
						t.Fatal("missing filtered candidate")
					}
					x, y := row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2
					f.Press(x, y)
					f.disabled = true
					f.Release(x, y)
				} else {
					f.disabled = true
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

func (f *comboSubmitTest) betweenBuilds(events ...func()) {
	f.events = events
	f.Frame()
}

func (f *comboSubmitTest) check(t *testing.T, query string, open bool, want ...string) {
	t.Helper()
	field, ok := f.AccessByRole(ui.RoleComboBox, "Choice")
	if !ok || !f.Focused("Choice") || field.Expanded != open || f.query != query {
		t.Fatalf("focused=%t open=%t query=%q, want focused open=%t query=%q",
			ok && f.Focused("Choice"), field.Expanded, f.query, open, query)
	}
	f.checkSelection(t, want...)
}

func (f *comboSubmitTest) checkSelection(t *testing.T, want ...string) {
	t.Helper()
	ids := f.ids
	if f.value != "" {
		ids = []string{f.value}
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

func (f *comboSubmitTest) checkMatches(t *testing.T, kind string) {
	t.Helper()
	role := ui.RoleOption
	if kind == "SearchSelect" {
		role = ui.RoleListItem
	}
	for _, name := range []string{"Beta", "Beta Plus"} {
		if row, ok := f.AccessByRole(role, name); !ok || row.Offscreen {
			t.Fatalf("missing visible candidate %q", name)
		}
	}
	if _, ok := f.AccessByRole(role, "Alpha"); ok {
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
				enter := func() { f.Key(0, ui.KeyEnter) }
				events := []func(){
					func() { f.Compose(tc.query, len(tc.query)) },
					func() { f.Key(ui.Ctrl, ui.KeyEnter) },
					func() { f.Type(tc.query) },
				}
				if !tc.rebuild {
					events = append(events, enter)
				}
				f.betweenBuilds(events...)
				if tc.rebuild {
					f.check(t, tc.query, true)
					enter()
				}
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

func TestComboCompositionBetweenBuilds(t *testing.T) {
	for _, kind := range []string{"SearchSelect", "MultiSelect", "Select"} {
		for _, key := range []struct {
			name              string
			candidate, submit ui.Modifiers
		}{{"Enter", 0, 0}, {"Shift+Enter", ui.Shift, ui.Shift}, {"Ctrl+Enter", ui.Ctrl, 0}} {
			t.Run(kind+"/"+key.name, func(t *testing.T) {
				f := newComboSubmitTest(t, kind)
				f.Type("Be")
				f.betweenBuilds(func() { f.Compose("x", 1) }, func() { f.Key(key.candidate, ui.KeyEnter) })
				f.check(t, "Be", true)
				f.checkMatches(t, kind)
				f.betweenBuilds(func() { f.Compose("", 0) }, func() { f.Key(key.submit, ui.KeyEnter) })
				f.checkChoice(t, kind, "Be", "beta")
			})
		}
	}
}

func TestComboCandidateChordAfterSubmit(t *testing.T) {
	for _, kind := range []string{"SearchSelect", "MultiSelect", "Select"} {
		t.Run(kind, func(t *testing.T) {
			f := newComboSubmitTest(t, kind)
			f.Type("Be")
			f.Key(0, ui.KeyDown)
			f.betweenBuilds(
				func() { f.Key(0, ui.KeyEnter) },
				func() { f.Compose("x", 1) },
				func() { f.Key(ui.Ctrl, ui.KeyEnter) },
			)
			f.checkChoice(t, kind, "Be", "plus")
		})
	}
}

func TestComboSubmitUsesCurrentFilteredRows(t *testing.T) {
	for _, kind := range []string{"SearchSelect", "MultiSelect", "Select"} {
		t.Run(kind+"/navigate after edit", func(t *testing.T) {
			f := newComboSubmitTest(t, kind)
			f.betweenBuilds(func() { f.Type("Be") }, func() { f.Key(0, ui.KeyDown) }, func() { f.Key(0, ui.KeyEnter) })
			f.checkChoice(t, kind, "Be", "plus")
		})
		t.Run(kind+"/previously empty", func(t *testing.T) {
			f := newComboSubmitTest(t, kind)
			f.Type("xyz")
			f.Key(ui.Cmd, ui.KeyA)
			f.betweenBuilds(func() { f.Type("Be") }, func() { f.Key(0, ui.KeyEnter) })
			f.checkChoice(t, kind, "Be", "beta")
		})
		t.Run(kind+"/query replaced before build", func(t *testing.T) {
			f := newComboSubmitTest(t, kind)
			f.Type("Al")
			f.betweenBuilds(func() { f.Key(0, ui.KeyEnter) }, func() { f.query = "Be" })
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
				// Start preedit as the key reaches the surface, after the
				// platform filter but before the editor handles this Enter.
				f.onEnter = func() { f.Compose("e", 1) }
				f.betweenBuilds(func() { f.Key(key.mods, ui.KeyEnter) })
				f.onEnter = nil
				f.check(t, "Be", true)
				f.checkMatches(t, kind)
				f.Key(0, ui.KeyEnter)
				f.checkChoice(t, kind, "Be", "beta")
			})
		}
	}
}

func TestComboNavigationAtFilteredEnd(t *testing.T) {
	for _, kind := range []string{"SearchSelect", "MultiSelect", "Select"} {
		for _, timing := range []string{"same frame", "after rebuild"} {
			t.Run(kind+"/"+timing, func(t *testing.T) {
				f := newComboSubmitTest(t, kind)
				down := func() { f.Key(0, ui.KeyDown) }
				enter := func() { f.Key(0, ui.KeyEnter) }
				events := []func(){func() { f.Type("Be") }, down, down}
				if timing == "same frame" {
					events = append(events, enter)
				}
				f.betweenBuilds(events...)
				if timing == "after rebuild" {
					enter()
				}
				f.checkSelection(t, "plus")
			})
		}
	}
}
