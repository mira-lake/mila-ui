package commandpalette_test

import (
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCompositionBetweenBuildsChoosesOnce(t *testing.T) {
	state := commandpalette.State{Open: ui.NewSignal(true)}
	items := []commandpalette.Item{{ID: "run", Label: "Run build"}}
	var chosen []string
	var events []func()
	builds := 0
	tt := tester(t, func() {
		builds++
		commandpalette.Palette(&state, items, commandpalette.Options{
			Title: prop.Str("Commands"), OnChoose: func(id string) { chosen = append(chosen, id) },
		})
	}, 600, 450)
	events = []func(){
		func() { tt.Compose("Run", 3) },
		func() { tt.Key(ui.Ctrl, ui.KeyEnter) },
		func() { tt.Type("Run") },
	}
	for _, event := range events {
		event()
		if builds != 1 {
			t.Fatal("unexpected rebuild between editor events")
		}
	}
	if !state.Open.Peek() || state.Query.Peek() != "Run" || len(chosen) != 0 || !tt.Focused("Commands") {
		t.Fatalf("candidate commit: open=%t query=%q chosen=%v focused=%t", state.Open.Peek(), state.Query.Peek(), chosen, tt.Focused("Commands"))
	}
	tt.Key(0, ui.KeyEnter)
	if state.Open.Peek() || len(chosen) != 1 || chosen[0] != "run" {
		t.Fatalf("Enter after candidate commit: open=%t chosen=%v", state.Open.Peek(), chosen)
	}

	state.Open.Set(true)
	tt.Frame()
	tt.Compose("x", 1)
	events = []func(){func() { tt.Compose("", 0) }, func() { tt.Key(0, ui.KeyEnter) }}
	for _, event := range events {
		event()
		if builds != 1 {
			t.Fatal("unexpected rebuild between editor events")
		}
	}
	if state.Open.Peek() || len(chosen) != 2 || chosen[1] != "run" {
		t.Fatalf("Enter after composition: open=%t chosen=%v", state.Open.Peek(), chosen)
	}
}

func TestPalettePreeditKeys(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  ui.Key
	}{
		{"enter", ui.KeyEnter}, {"escape", ui.KeyEscape}, {"tab", ui.KeyTab}, {"up", ui.KeyUp}, {"down", ui.KeyDown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			items := []commandpalette.Item{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}}
			state := commandpalette.State{Open: ui.NewSignal(true)}
			outer := ui.NewSignal(true)
			var tt *ui.Tester

			var mark bool
			var chosen, searches []string
			tt = tester(t, func() {
				ui.DialogBase(outer, func(_, panel ui.Element) {
					panel.Style(st.Size(400, 300))
					commandpalette.Palette(&state, items, commandpalette.Options{
						Title: prop.Str("Commands"), HostFiltered: prop.True, OnChoose: func(id string) { chosen = append(chosen, id) }, OnSearch: func(query string) { searches = append(searches, query) },
						Configure: func(p ui.Element) {
							p.ObserveInput(func(ev ui.InputEvent) {
								if mark && ev.Kind == ui.InputKeyDown {
									mark = false
									tt.Compose("ni", 2)
								}
							})
						},
					})
				})
			}, 640, 480)
			mark = true
			tt.Key(0, tc.key)
			tt.Type("你")
			first, _ := tt.AccessByRole(ui.RoleListItem, "First")
			if mark || !state.Open.Peek() || !outer.Peek() || !tt.Focused("Commands") || !first.Selected || len(chosen)+len(searches) != 0 || state.Query.Peek() != "你" {
				t.Fatalf("candidate key: open=%v outer=%v first=%v query=%q chosen=%v searches=%v", state.Open.Peek(), outer.Peek(), first.Selected, state.Query.Peek(), chosen, searches)
			}
			tt.Key(0, tc.key)
			switch tc.key {
			case ui.KeyUp, ui.KeyDown:
				second, _ := tt.AccessByRole(ui.RoleListItem, "Second")
				if !state.Open.Peek() || !second.Selected {
					t.Fatal("ordinary navigation did not move the highlight")
				}
			case ui.KeyEnter:
				if state.Open.Peek() || len(chosen) != 1 || chosen[0] != "a" {
					t.Fatalf("ordinary Enter: open=%v chosen=%v", state.Open.Peek(), chosen)
				}
			case ui.KeyTab:
				if state.Open.Peek() || len(searches) != 1 || searches[0] != "你" {
					t.Fatalf("ordinary Tab: open=%v searches=%v", state.Open.Peek(), searches)
				}
			case ui.KeyEscape:
				if state.Open.Peek() || !outer.Peek() {
					t.Fatal("ordinary Escape should close only the palette")
				}
			}
		})
	}
}
