package commandpalette_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
)

func TestCompositionBetweenBuildsChoosesOnce(t *testing.T) {
	state := commandpalette.State{Open: true}
	items := []commandpalette.Item{{ID: "run", Label: "Run build"}}
	var chosen []string
	var events []func()
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		commandpalette.Palette(c, &state, items, commandpalette.Options{
			Title: "Commands", OnChoose: func(id string) { chosen = append(chosen, id) },
		})
		frame := builds
		for _, event := range events {
			c.WriteClipboardThen("", func(error) {
				if builds != frame {
					t.Fatal("unexpected build between editor events")
				}
				event()
			})
		}
		events = nil
	}, 600, 450)
	events = []func(){
		func() { tt.Compose("Run", 3) },
		func() { tt.Key(ui.Ctrl, ui.KeyEnter) },
		func() { tt.Type("Run") },
	}
	tt.Frame()
	if !state.Open || state.Query != "Run" || len(chosen) != 0 || !tt.Focused("Commands") {
		t.Fatalf("candidate commit: open=%t query=%q chosen=%v focused=%t", state.Open, state.Query, chosen, tt.Focused("Commands"))
	}
	tt.Key(0, ui.KeyEnter)
	if state.Open || len(chosen) != 1 || chosen[0] != "run" {
		t.Fatalf("Enter after candidate commit: open=%t chosen=%v", state.Open, chosen)
	}

	state.Open = true
	tt.Frame()
	tt.Compose("x", 1)
	events = []func(){func() { tt.Compose("", 0) }, func() { tt.Key(0, ui.KeyEnter) }}
	tt.Frame()
	if state.Open || len(chosen) != 2 || chosen[1] != "run" {
		t.Fatalf("Enter after composition: open=%t chosen=%v", state.Open, chosen)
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
			state := commandpalette.State{Open: true}
			outer := true
			var tt *ui.Tester
			var batch func()
			var mark bool
			var chosen, searches []string
			tt = ui.NewTester(func(c *ui.Context) {
				if run := batch; run != nil {
					batch = nil
					run()
				}
				ui.DialogBase(c.Key("outer"), &outer, func(_, panel ui.Element) {
					panel.Children(func() {
						p := commandpalette.Palette(c, &state, items, commandpalette.Options{
							Title: "Commands", HostFiltered: true, OnChoose: func(id string) { chosen = append(chosen, id) },
							OnSearch: func(query string) { searches = append(searches, query) },
						})
						if p.Valid() {
							p.ObserveInput(func(ev ui.InputEvent) {
								// Mark during capture so the raw key reaches the palette.
								if mark && ev.Kind == ui.InputKeyDown {
									mark = false
									tt.Compose("ni", 2)
								}
							})
						}
					})
				})
			}, 640, 480)
			batch = func() { mark = true; tt.Key(0, tc.key); tt.Type("你") }
			tt.Frame()
			first, _ := tt.AccessByRole(ui.RoleOption, "First")
			if mark || !state.Open || !outer || !tt.Focused("Commands") || !first.Selected || len(chosen)+len(searches) != 0 || state.Query != "你" {
				t.Fatalf("candidate key: open=%v outer=%v first=%v query=%q chosen=%v searches=%v", state.Open, outer, first.Selected, state.Query, chosen, searches)
			}
			tt.Key(0, tc.key)
			switch tc.key {
			case ui.KeyUp, ui.KeyDown:
				second, _ := tt.AccessByRole(ui.RoleOption, "Second")
				if !state.Open || !second.Selected {
					t.Fatal("ordinary navigation did not move the highlight")
				}
			case ui.KeyEnter:
				if state.Open || len(chosen) != 1 || chosen[0] != "a" {
					t.Fatalf("ordinary Enter: open=%v chosen=%v", state.Open, chosen)
				}
			case ui.KeyTab:
				if state.Open || len(searches) != 1 || searches[0] != "你" {
					t.Fatalf("ordinary Tab: open=%v searches=%v", state.Open, searches)
				}
			case ui.KeyEscape:
				if state.Open || !outer {
					t.Fatal("ordinary Escape should close only the palette")
				}
			}
		})
	}
}
