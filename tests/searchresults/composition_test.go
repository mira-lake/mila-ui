package searchresults_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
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
			var tt *ui.Tester
			var batch func()
			mark, calls := false, 0
			tt = ui.NewTester(func(c *ui.Context) {
				if run := batch; run != nil {
					batch = nil
					run()
				}
				searchresults.Panel(c, &s, searchresults.Options{Width: 840, ReduceMotion: true, OnSearch: func(searchresults.Request) { calls++ }}).ObserveInput(func(ev ui.InputEvent) {
					if mark && ev.Kind == ui.InputKeyDown {
						mark = false
						tt.Compose("wen", 3)
					}
				})
			}, 860, 520)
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
			batch = func() {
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
						tt.Press(x, y)
						tt.Release(x-b.Bounds.W, y)
					}
					tt.Compose("wen", 3)
					tt.Press(x, y)
					if action != "held search button" {
						tt.Release(x, y)
					}
				}
			}
			tt.Frame()
			if action != "down" {
				tt.Type("文")
			}
			if action == "held search button" {
				tt.Release(x, y)
			}
			if mark || calls != 0 || len(s.Results()) != 1 || s.Query != "文" || !tt.Focused("Search files") {
				t.Fatalf("candidate action: calls=%d results=%d query=%q focused=%v", calls, len(s.Results()), s.Query, tt.Focused("Search files"))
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
					tt.ClickAt(x, y)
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
	enabled, calls := true, 0
	tt := ui.NewTester(func(c *ui.Context) {
		o := searchresults.Options{Width: 800, ReduceMotion: true}
		if enabled {
			o.OnSearch = func(searchresults.Request) { calls++ }
		}
		searchresults.Panel(c, &state, o)
	}, 820, 420)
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
	tt.Press(x, y)
	enabled = false
	tt.Frame()
	tt.Release(x, y)
	tt.Type("文")
	enabled = true
	tt.Frame()
	if calls != 0 {
		t.Fatal("a disabled press submitted the query")
	}
	tt.ClickAt(x, y)
	if calls != 1 || state.RanQuery() != "文" {
		t.Fatalf("fresh search: calls=%d query=%q", calls, state.RanQuery())
	}
}
