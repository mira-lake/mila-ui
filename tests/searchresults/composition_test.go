package searchresults_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/searchresults"
)

func TestQueryPreeditActions(t *testing.T) {
	for _, action := range []string{"enter", "down", "search button", "held search button", "released outside before composition"} {
		t.Run(action, func(t *testing.T) {
			var s searchresults.State
			hit := hits(t, searchresults.NewDocument("note", "1", "Note", "note.txt", "文"), "文")[0]
			if !s.Apply(s.Begin("文"), searchresults.Batch{Results: []searchresults.Result{hit}}) {
				t.Fatal("could not adopt result")
			}
			var tt *testkit.Harness
			mark, calls := false, 0
			tt = testkit.New(t, func() {
				searchresults.Panel(&s, searchresults.Options{Width: 840, OnSearch: func(searchresults.Request) { calls++ }}).ObserveInput(func(ev ui.InputEvent) {
					if mark && ev.Kind == ui.InputKeyDown {
						mark = false
						tt.Compose("wen", 3)
					}
				})
			}, testkit.WithSize(860, 520), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			if err := tt.Click("Search files"); err != nil {
				t.Fatal(err)
			}
			if action == "down" {
				tt.Key(0, ui.KeyEnd)
			} else {
				tt.Key(ui.Ctrl, ui.KeyA)
			}
			b, ok := tt.AccessByRole(ui.RoleButton, "Search")
			if !ok {
				t.Fatal("missing search button")
			}
			x, y := b.Bounds.X+b.Bounds.W/2, b.Bounds.Y+b.Bounds.H/2
			switch action {
			case "enter", "down":
				key := ui.KeyEnter
				if action == "down" {
					key = ui.KeyDown
				}
				mark = true
				tt.Key(0, key)
				if action == "down" {
					tt.Compose("", 0)
				}
			default:
				if action == "released outside before composition" {
					tt.Press(ui.Point{X: x, Y: y}, 0)
					tt.Release(ui.Point{X: x - b.Bounds.W, Y: y})
				}
				tt.Compose("wen", 3)
				tt.Press(ui.Point{X: x, Y: y}, 0)
				if action != "held search button" {
					tt.Release(ui.Point{X: x, Y: y})
				}
			}
			tt.Frame()
			if action != "down" {
				tt.Type("文")
			}
			if action == "held search button" {
				tt.Release(ui.Point{X: x, Y: y})
			}
			if mark || calls != 0 || len(s.Results()) != 1 || s.Query() != "文" || !tt.Focused("Search files") {
				t.Fatalf("candidate action: calls=%d results=%d query=%q focused=%v", calls, len(s.Results()), s.Query(), tt.Focused("Search files"))
			}
			switch action {
			case "down":
				tt.Key(0, ui.KeyDown)
				if !tt.Focused("Text matches") || calls != 0 {
					t.Fatal("ordinary Down did not focus matches")
				}
			default:
				if action == "enter" {
					tt.Key(0, ui.KeyEnter)
				} else {
					tt.ClickAt(ui.Point{X: x, Y: y})
				}
				if calls != 1 || len(s.Results()) != 0 || s.RanQuery() != "文" {
					t.Fatalf("ordinary search: calls=%d results=%d query=%q", calls, len(s.Results()), s.RanQuery())
				}
			}
		})
	}
}

func TestSearchButtonRetiresDisabledPress(t *testing.T) {
	var state searchresults.State
	disabled, calls := ui.NewSignal(false), 0
	tt := testkit.New(t, func() {
		o := searchresults.Options{Width: 800, SearchDisabled: disabled.Get}
		o.OnSearch = func(searchresults.Request) { calls++ }
		searchresults.Panel(&state, o)
	}, testkit.WithSize(820, 420), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	if err := tt.Click("Search files"); err != nil {
		t.Fatal(err)
	}
	tt.Compose("wen", 3)
	button, ok := tt.AccessByRole(ui.RoleButton, "Search")
	if !ok {
		t.Fatal("missing search button")
	}
	x, y := button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	disabled.Set(true)
	tt.Frame()
	tt.Release(ui.Point{X: x, Y: y})
	tt.Type("文")
	disabled.Set(false)
	tt.Frame()
	if calls != 0 {
		t.Fatal("a disabled press submitted the query")
	}
	tt.ClickAt(ui.Point{X: x, Y: y})
	if calls != 1 || state.RanQuery() != "文" {
		t.Fatalf("fresh search: calls=%d query=%q", calls, state.RanQuery())
	}
}

func TestSearchPressAcrossHiddenPanel(t *testing.T) {
	var state searchresults.State
	hidden := ui.NewSignal(false)
	h := testkit.New(t, func() {
		searchresults.Panel(&state, searchresults.Options{
			Width:    800,
			OnSearch: func(searchresults.Request) { t.Error("stale search") },
		}).Hidden(hidden)
	}, testkit.WithSize(820, 420))
	h.SetLocale("en")
	h.MustClick("Search files")
	h.Type("word")
	at := h.MustAccessByRole(ui.RoleButton, "Search").Bounds.Center()
	h.Press(at, 0)
	hidden.Set(true)
	h.Frame()
	hidden.Set(false)
	h.Frame()
	h.Release(at)
}
