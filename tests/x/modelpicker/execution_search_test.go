package modelpicker_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

type executionSearchTest struct {
	*testkit.Harness
	state     modelpicker.State
	model     string
	models    []modelpicker.Model
	disabled  bool
	changes   []string
	enqueue   func([]func())
	settings  *ui.Signal[int]
	beforeKey func()
}

func newExecutionSearchTest(t *testing.T, inline bool) *executionSearchTest {
	t.Helper()
	f := &executionSearchTest{model: "alpha"}
	f.models = []modelpicker.Model{
		{ID: "alpha", Label: "Alpha"},
		{ID: "old", Label: "Beta Legacy", Disabled: true},
		{ID: "beta", Label: "Beta"},
		{ID: "plus", Label: "Beta Plus"},
		{ID: "gamma", Label: "Gamma"},
	}
	f.settings = ui.NewSignal(0)
	builds := 0
	f.Harness = testkit.NewToolbar(t, 760, 560, false, func() {
		c := ui.Current()
		builds++

		observe := func(ev ui.InputEvent) {
			if fn := f.beforeKey; ev.Kind == ui.InputKeyDown && fn != nil {
				f.beforeKey = nil
				fn()
			}
		}
		opts := modelpicker.Options{
			OnSearchInput:     func(inp *ui.TextInputElement) { inp.ObserveInput(observe) },
			Models:            func() []modelpicker.Model { f.settings.Get(); return f.models },
			ModelID:           func() string { f.settings.Get(); return f.model },
			SearchPlaceholder: prop.Str("Filter models"),
			OnModelChange: func(id string) {
				f.model = id
				f.settings.Set(f.settings.Peek() + 1)
				f.changes = append(f.changes, id)
			},
		}
		dis := func() bool { f.settings.Get(); return f.disabled }
		if inline {
			modelpicker.Panel(&f.state, opts, 0).Disabled(dis)
		} else {
			modelpicker.Picker(&f.state, opts).Disabled(dis)
		}
		// Tester settles ordinary calls individually. Queue these events after
		// this build so they reach the mounted editor before the next build.
		f.enqueue = func(events []func()) {
			frame := builds
			c.Post(func() {
				for _, event := range events {
					if builds != frame {
						t.Fatal("unexpected build between input events")
					}
					event()
				}
			})
		}
	})
	if !inline {
		f.Harness.MustClick("Alpha")
	}
	return f
}

func (f *executionSearchTest) betweenBuilds(events ...func()) {
	f.enqueue(events)
	f.Frame()
}

func (f *executionSearchTest) check(t *testing.T, query string, changes ...string) {
	t.Helper()
	field, ok := f.AccessByRole(ui.RoleTextField, "Filter models")
	if !ok || !field.Focused || f.state.Query != query || !slices.Equal(f.changes, changes) {
		t.Fatalf("field present=%t focused=%t query=%q changes=%q, want focused field with query=%q changes=%q",
			ok, field.Focused, f.state.Query, f.changes, query, changes)
	}
}

func TestExecutionSearchCandidateCommit(t *testing.T) {
	for _, tc := range []struct {
		name, query string
		rebuild     bool
		want        []string
	}{
		{name: "same frame", query: "Be", want: []string{"beta"}},
		{name: "after rebuild", query: "Be", rebuild: true, want: []string{"beta"}},
		{name: "no matches", query: "xyz"},
		{name: "only disabled matches", query: "Legacy"},
	} {
		for _, entry := range []string{"picker", "panel"} {
			t.Run(entry+"/"+tc.name, func(t *testing.T) {
				f := newExecutionSearchTest(t, entry == "panel")
				f.Harness.MustClick("Filter models")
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
					f.check(t, tc.query)
					enter()
				}
				f.check(t, tc.query, tc.want...)
			})
		}
	}
}

func TestExecutionSearchCompositionBetweenBuilds(t *testing.T) {
	for _, tc := range []struct {
		name string
		mods ui.Modifiers
	}{{"Enter", 0}, {"Ctrl+Enter", ui.Ctrl}} {
		t.Run(tc.name, func(t *testing.T) {
			f := newExecutionSearchTest(t, false)
			f.Harness.MustClick("Filter models")
			f.Type("Be")
			f.betweenBuilds(func() { f.Compose("x", 1) }, func() { f.Key(tc.mods, ui.KeyEnter) })
			f.check(t, "Be")
			f.betweenBuilds(func() { f.Compose("", 0) }, func() { f.Key(0, ui.KeyEnter) })
			f.check(t, "Be", "beta")
		})
	}
}

func TestExecutionSearchCandidateConfirmationAfterSubmit(t *testing.T) {
	f := newExecutionSearchTest(t, false)
	f.Harness.MustClick("Filter models")
	f.Type("Be")
	f.betweenBuilds(
		func() { f.Key(0, ui.KeyEnter) },
		func() { f.Compose("x", 1) },
		func() { f.Key(ui.Ctrl, ui.KeyEnter) },
	)
	f.check(t, "Be", "beta")
}

func TestExecutionSearchBetweenBuildsNavigation(t *testing.T) {
	for _, tc := range []struct {
		name       string
		openSearch bool
		step       ui.Key
		want       string
	}{
		{name: "panel type to search", want: "beta"},
		{name: "filtered down", openSearch: true, step: ui.KeyDown, want: "plus"},
		{name: "filtered up", openSearch: true, step: ui.KeyUp, want: "plus"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newExecutionSearchTest(t, false)
			if tc.openSearch {
				f.Harness.MustClick("Filter models")
			}
			events := []func(){func() { f.Type("Be") }}
			if tc.step != 0 {
				events = append(events, func() { f.Key(0, tc.step) })
			}
			f.betweenBuilds(append(events, func() { f.Key(0, ui.KeyEnter) })...)
			f.check(t, "Be", tc.want)
		})
	}
}

func TestExecutionSearchSubmitUsesCurrentCatalog(t *testing.T) {
	for _, entry := range []string{"picker", "panel"} {
		t.Run(entry, func(t *testing.T) {
			f := newExecutionSearchTest(t, entry == "panel")
			f.Harness.MustClick("Filter models")
			f.Type("Be")
			enter := func() { f.Key(0, ui.KeyEnter) }
			f.betweenBuilds(enter, func() { f.models[2].Disabled = true })
			f.check(t, "Be", "plus")
			f.betweenBuilds(enter, func() { f.models = f.models[:2]; f.settings.Set(f.settings.Peek() + 1) })
			f.check(t, "Be", "plus")
		})
	}
}

func TestModelPickerEscapeAfterModelsRemoved(t *testing.T) {
	var state modelpicker.State
	rev := ui.NewSignal(0)
	models := []modelpicker.Model{{ID: "one", Label: "One"}}
	tt := testkit.NewToolbar(t, 760, 560, false, func() {
		modelpicker.Picker(&state, modelpicker.Options{
			Models:            func() []modelpicker.Model { rev.Get(); return models },
			ModelID:           prop.Str("one"),
			Permissions:       testkit.Fixed(sampleExecutionPermissions()),
			SearchPlaceholder: prop.Str("Filter models"),
		})
	})
	tt.MustClick("One")
	tt.MustClick("Filter models")
	tt.Type("on")
	models = nil
	rev.Set(1)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTextField, "Filter models"); ok || !state.Open {
		t.Fatalf("missing permission-only popup: field=%t open=%t", ok, state.Open)
	}
	tt.Key(0, ui.KeyEscape)
	if state.Open || state.Query != "" {
		t.Fatalf("Escape left popup open=%t query=%q", state.Open, state.Query)
	}
}

func TestExecutionSearchCompositionNavigation(t *testing.T) {
	f := newExecutionSearchTest(t, false)
	f.Harness.MustClick("Filter models")
	f.Type("Be")
	f.Compose("x", 1)
	f.Key(0, ui.KeyDown)
	f.Key(0, ui.KeyEscape)
	f.check(t, "Be")

	endComposition := func() { f.Compose("", 0) }
	f.betweenBuilds(endComposition, func() { f.Key(0, ui.KeyDown) })
	f.Key(0, ui.KeyEnter)
	f.check(t, "Be", "plus")

	f.Compose("x", 1)
	f.betweenBuilds(endComposition, func() { f.Key(0, ui.KeyEscape) })
	if _, expanded := f.AccessByRole(ui.RoleTextField, "Filter models"); !f.state.Open || f.state.Query != "" || expanded {
		t.Fatalf("Escape after composition: open=%t query=%q expanded=%t", f.state.Open, f.state.Query, expanded)
	}
	f.Key(0, ui.KeyEscape)
	trigger, ok := f.AccessByRole(ui.RoleButton, "Beta Plus")
	if f.state.Open || !ok || !trigger.Focused {
		t.Fatalf("second Escape: open=%t trigger focused=%t", f.state.Open, trigger.Focused)
	}
}

func TestExecutionSearchRoutedCandidateKeys(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  ui.Key
	}{{"Enter", ui.KeyEnter}, {"Down", ui.KeyDown}, {"Up", ui.KeyUp}, {"Escape", ui.KeyEscape}} {
		for _, entry := range []string{"panel", "picker"} {
			t.Run(entry+"/"+tc.name, func(t *testing.T) {
				f := newExecutionSearchTest(t, entry == "panel")
				f.Harness.MustClick("Filter models")
				f.Type("Be")
				// Deliver preedit after the platform key filter, before the field
				// receives the key. Cancel before the next build sees the field.
				f.betweenBuilds(func() {
					f.beforeKey = func() { f.Compose("字", 1) }
					f.Key(0, tc.key)
					if f.beforeKey != nil {
						t.Fatal("candidate key did not reach the input observer")
					}
					f.Compose("", 0)
				})
				f.check(t, "Be")
				f.Key(0, ui.KeyEnter)
				f.check(t, "Be", "beta")
				f.Key(0, ui.KeyDown)
				f.Key(0, ui.KeyEnter)
				f.check(t, "Be", "beta", "plus")
			})
		}
	}
}

func TestExecutionSearchOrdinaryEnterBeforeCandidateEnter(t *testing.T) {
	f := newExecutionSearchTest(t, true)
	f.Harness.MustClick("Filter models")
	f.Type("Be")
	f.betweenBuilds(func() {
		f.Key(0, ui.KeyEnter)
		f.beforeKey = func() { f.Compose("字", 1) }
		f.Key(0, ui.KeyEnter)
	})
	f.check(t, "Be", "beta")
}

func TestExecutionInlineSearchEscapeKeepsPanelFocus(t *testing.T) {
	f := newExecutionSearchTest(t, true)
	f.Harness.MustClick("Filter models")
	f.Type("Be")
	f.Key(0, ui.KeyEscape)
	if _, expanded := f.AccessByRole(ui.RoleTextField, "Filter models"); f.state.Query != "" || expanded {
		t.Fatalf("first Escape: query=%q expanded=%t", f.state.Query, expanded)
	}
	f.Key(0, ui.KeyEscape)
	f.Type("Plus")
	f.check(t, "Plus")
}

func TestExecutionSearchDisabledBeforeSubmit(t *testing.T) {
	for _, entry := range []string{"picker", "panel"} {
		t.Run(entry, func(t *testing.T) {
			inline := entry == "panel"
			f := newExecutionSearchTest(t, inline)
			f.Harness.MustClick("Filter models")
			f.betweenBuilds(
				func() { f.Type("Be") },
				func() { f.Key(0, ui.KeyEnter) },
				func() { f.disabled = true; f.settings.Set(f.settings.Peek() + 1) },
			)
			if len(f.changes) != 0 {
				t.Fatalf("disabled before submit: changes=%q", f.changes)
			}
			if inline {
				if field, ok := f.AccessByRole(ui.RoleTextField, "Filter models"); !ok || !field.Disabled {
					t.Fatal("inline search should remain mounted and disabled")
				}
			} else if f.state.Open || f.state.Query != "" {
				t.Fatalf("disabled picker: open=%t query=%q", f.state.Open, f.state.Query)
			}
		})
	}
}

func TestExecutionSearchReopensAfterCandidateConfirmation(t *testing.T) {
	f := newExecutionSearchTest(t, false)
	f.Harness.MustClick("Filter models")
	f.Type("Be")
	f.Compose("x", 1)
	f.Key(ui.Ctrl, ui.KeyEnter)
	f.check(t, "Be")
	f.betweenBuilds(func() { f.Compose("", 0) }, func() { f.Key(0, ui.KeyEnter) }, f.state.Dismiss)
	if f.state.Open || f.state.Query != "" || len(f.changes) != 0 {
		t.Fatalf("after closing: open=%t query=%q changes=%q", f.state.Open, f.state.Query, f.changes)
	}
	f.Harness.MustClick("Alpha")
	f.Harness.MustClick("Filter models")
	f.check(t, "")
	f.Type("Plus")
	f.Key(0, ui.KeyEnter)
	f.check(t, "Plus", "plus")
}

func TestExecutionSearchTruncatedModelHint(t *testing.T) {
	f := newExecutionSearchTest(t, true)
	const label = "Beta extended edition with a long model name"
	f.models[2].Label = label
	f.models[2].Provider = "Channel"
	f.settings.Set(1)
	f.Frame()
	f.MustClick("Filter models")
	f.Type("Beta")
	r := f.MustAccessByRole(ui.RoleListItem, label).Bounds
	f.MoveTo(ui.Point{X: r.X + 32, Y: r.Center().Y})
	f.Advance(time.Second)
	f.MustAccessByRole(ui.RoleTooltip, label+" · Channel")
}

func TestExecutionSearchSingleModelFitsViewport(t *testing.T) {
	f := newExecutionSearchTest(t, true)
	const name = "Alpha Extended Edition"
	f.models = []modelpicker.Model{{ID: "alpha", Label: name, Meta: "1000000 tokens"}}
	f.settings.Set(1)
	f.Frame()
	viewport := func() ui.Rect { return f.MustAccessByRole(ui.RoleList, "Model").Bounds }
	row := func() ui.Rect { return f.MustAccessByRole(ui.RoleListItem, name).Bounds }
	idle := row()
	padding := idle.Y - viewport().Y
	f.MustClick("Filter models")
	f.Type("Alpha")
	f.Frame()
	list, hit := viewport(), row()
	if hit.H <= idle.H || hit.Y < list.Y+padding-.5 || hit.Y+hit.H > list.Y+list.H-padding+.5 || list.H > hit.H+2*padding+.5 {
		t.Fatalf("wrapped result %v should fit viewport %v with padding %v (idle %v)", hit, list, padding, idle)
	}
}

func TestExecutionSearchStacksOnlyCrowdedMetadata(t *testing.T) {
	f := newExecutionSearchTest(t, true)
	const long = "Beta Extended Edition"
	f.models = []modelpicker.Model{{ID: "alpha", Label: "Alpha"}, {ID: "short", Label: "Beta", Meta: "1M"}}
	for i := 0; i < 10; i++ {
		id := fmt.Sprintf("m%d", i)
		f.models = append(f.models, modelpicker.Model{ID: id, Label: fmt.Sprintf("%s %d", long, i), Meta: "1000000 tokens"})
	}

	f.settings.Set(1)
	f.Frame()
	first := long + " 0"
	row := func(name string) ui.Rect { return f.MustAccessByRole(ui.RoleListItem, name).Bounds }
	idle := row(first)
	listHeight := f.MustAccessByRole(ui.RoleList, "Model").Bounds.H
	f.MustClick("Filter models")
	f.Type("Beta")
	f.Frame()
	search := row(first)
	if search.H <= idle.H || row("Beta").H != idle.H {
		t.Errorf("idle=%v search=%v short=%v", idle, search, row("Beta"))
	}
	for i := 0; i < 10; i++ {
		f.Key(0, ui.KeyDown)
	}
	f.Advance(time.Second)
	viewport := f.MustAccessByRole(ui.RoleList, "Model").Bounds
	if viewport.H != listHeight {
		t.Errorf("filtering changed viewport height from %v to %v", listHeight, viewport.H)
	}
	if last := row(long + " 9"); last.H != search.H || last.Y < viewport.Y || last.Y+last.H > viewport.Y+viewport.H+.5 {
		t.Fatalf("last hit not revealed: %v", last)
	}
	f.Key(0, ui.KeyEnter)
	f.check(t, "Beta", "m9")
}
