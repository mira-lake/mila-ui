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
	if _, live := any(ui.TextKey{}).(interface{ Composing() bool }); !live {
		if !state.Open || len(chosen) != 1 {
			t.Fatalf("active build snapshot: open=%t chosen=%v", state.Open, chosen)
		}
		tt.Key(0, ui.KeyEnter)
	}
	if state.Open || len(chosen) != 2 || chosen[1] != "run" {
		t.Fatalf("Enter after composition: open=%t chosen=%v", state.Open, chosen)
	}
}
