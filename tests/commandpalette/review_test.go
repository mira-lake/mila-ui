package commandpalette_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
)

func TestSearchFieldsAndLiveReplacement(t *testing.T) {
	for _, query := range []string{" ALPHA\tBeTa\nGAMMA delta DOC-42 ", "中文 beta"} {
		t.Run(query, func(t *testing.T) {
			s := commandpalette.State{Open: true, Query: query}
			items := []commandpalette.Item{
				{ID: "alpha", Label: "中文 Beta", Detail: "Gamma", Keywords: "Delta", Meta: "DOC-42"},
				{ID: "other", Label: "Beta"},
			}
			var chosen []string
			tt := ui.NewTester(func(c *ui.Context) {
				commandpalette.Palette(c, &s, items, commandpalette.Options{Title: "Commands", OnChoose: func(id string) {
					if s.Open {
						t.Error("callback preceded dismissal")
					}
					chosen = append(chosen, id)
				}})
			}, 600, 500)
			if _, ok := tt.AccessByRole(ui.RoleOption, "中文 Beta"); !ok {
				t.Fatal("searched fields did not match")
			}
			if _, ok := tt.AccessByRole(ui.RoleOption, "Beta"); ok {
				t.Fatal("query words did not AND")
			}
			// Mutating the existing backing array must take effect without an identity change.
			items[0].Meta = "removed"
			items[0].Label = "Replaced"
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			if len(chosen) != 0 {
				t.Fatal("stale result invoked")
			}
			s.Query = "replaced"
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			if len(chosen) != 1 || chosen[0] != "alpha" {
				t.Fatalf("replacement choice: %v", chosen)
			}
		})
	}
}

// BenchmarkPaletteFrame measures the public rendering path, including native
// Tester frame work. Data setup and initial layout are outside the timed region.
func BenchmarkPaletteFrame(b *testing.B) {
	items := make([]commandpalette.Item, 1000)
	for i := range items {
		items[i] = commandpalette.Item{ID: fmt.Sprint(i), Label: "Open project", Detail: "Project documentation", Keywords: "workspace guide", Meta: "DOC-42", Group: "Projects"}
	}
	for _, mode := range []string{"closed", "miss", "match", "loading", "error", "host"} {
		b.Run(mode, func(b *testing.B) {
			s := commandpalette.State{Open: mode != "closed", Query: "PROJECT guide"}
			o := commandpalette.Options{Title: "Commands", Loading: mode == "loading", HostFiltered: mode == "host"}
			if mode == "miss" {
				s.Query = "not-present"
			}
			if mode == "error" {
				o.Error = "Unavailable"
			}
			tt := ui.NewTester(func(c *ui.Context) { commandpalette.Palette(c, &s, items, o) }, 800, 640)
			tt.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				tt.Frame()
			}
		})
	}
}

func TestUnavailableResultsDoNotScanItems(t *testing.T) {
	items := make([]commandpalette.Item, 1000)
	for i := range items {
		items[i] = commandpalette.Item{ID: fmt.Sprint(i), Label: "Project", Keywords: "guide"}
	}
	for _, mode := range []string{"closed", "loading", "error"} {
		t.Run(mode, func(t *testing.T) {
			s := commandpalette.State{Open: mode != "closed", Query: "PROJECT"}
			o := commandpalette.Options{Loading: mode == "loading"}
			if mode == "error" {
				o.Error = "Unavailable"
			}
			var current []commandpalette.Item
			tt := ui.NewTester(func(c *ui.Context) { commandpalette.Palette(c, &s, current, o) }, 800, 640)
			empty := testing.AllocsPerRun(10, tt.Frame)
			current = items
			full := testing.AllocsPerRun(10, tt.Frame)
			if full > empty+10 {
				t.Fatalf("unavailable results allocate with item count: empty=%g full=%g", empty, full)
			}
		})
	}
}

func TestWavePaletteScopeDismissal(t *testing.T) {
	for _, cause := range []string{"window", "route", "disabled", "unmount", "replacement"} {
		t.Run(cause, func(t *testing.T) {
			first := commandpalette.State{Open: true, Query: "alpha"}
			second := commandpalette.State{Open: true, Query: "beta"}
			current := &first
			var hidden, disabled, unmounted bool
			calls := 0
			items := []commandpalette.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Hidden(hidden).Disabled(disabled).Children(func() {
					if !unmounted {
						c.Key("commands")
						commandpalette.Palette(c, current, items, commandpalette.Options{Title: "Commands", OnChoose: func(string) { calls++ }})
					}
				})
			}, 600, 450)
			if !tt.Focused("Commands") {
				t.Fatal("initial palette did not receive focus")
			}
			switch cause {
			case "window":
				tt.SetWindowHidden(true)
				if first.Open {
					t.Fatal("window hide did not dismiss palette")
				}
				tt.SetWindowHidden(false)
			case "route":
				hidden = true
			case "disabled":
				disabled = true
			case "unmount":
				unmounted = true
			case "replacement":
				current = &second
			}
			tt.Frame()
			tt.Frame()
			if first.Open || first.Query != "alpha" || calls != 0 {
				t.Fatalf("retired palette open=%t query=%q callbacks=%d", first.Open, first.Query, calls)
			}
			_, visible := tt.AccessByRole(ui.RoleDialog, "Commands")
			if visible != (cause == "replacement") {
				t.Fatalf("dialog visibility after %s = %t", cause, visible)
			}
			if cause == "replacement" {
				tt.Key(0, ui.KeyEnter)
				if second.Open || calls != 1 {
					t.Fatalf("replacement did not receive input: open=%t callbacks=%d", second.Open, calls)
				}
			}
		})
	}
}

func TestWavePaletteReentrantReopen(t *testing.T) {
	s := commandpalette.State{Open: true}
	var chosen []string
	tt := ui.NewTester(func(c *ui.Context) {
		commandpalette.Palette(c, &s, []commandpalette.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}},
			commandpalette.Options{Title: "Commands", OnChoose: func(id string) {
				if s.Open {
					t.Error("palette still open in callback")
				}
				chosen = append(chosen, id)
				s.Open = len(chosen) == 1
			}})
	}, 600, 450)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if len(chosen) != 1 || chosen[0] != "b" || !s.Open || !tt.Focused("Commands") {
		t.Fatalf("reentrant reopening failed: chosen=%v open=%t", chosen, s.Open)
	}
	tt.Key(0, ui.KeyEnter)
	if len(chosen) != 2 || chosen[1] != "a" || s.Open {
		t.Fatalf("new opening inherited previous navigation: chosen=%v open=%t", chosen, s.Open)
	}
}

func TestWavePaletteIMECommit(t *testing.T) {
	s := commandpalette.State{Open: true}
	chosen := ""
	tt := ui.NewTester(func(c *ui.Context) {
		commandpalette.Palette(c, &s, []commandpalette.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}},
			commandpalette.Options{Title: "Commands", OnChoose: func(id string) { chosen = id }})
	}, 600, 450)
	tt.Compose("Beta", 4)
	tt.Key(0, ui.KeyEnter)
	if !s.Open || s.Query != "" || chosen != "" {
		t.Fatal("composition Enter reached the command palette")
	}
	tt.Type("Beta")
	if !s.Open || s.Query != "Beta" || chosen != "" {
		t.Fatalf("IME commit invoked a command: open=%t query=%q chosen=%q", s.Open, s.Query, chosen)
	}
	tt.Key(0, ui.KeyEnter)
	if s.Open || chosen != "b" {
		t.Fatalf("explicit Enter failed: open=%t chosen=%q", s.Open, chosen)
	}
}

func TestWavePaletteInvalidIDs(t *testing.T) {
	defer func() {
		if failure := recover(); failure != nil {
			t.Errorf("invalid catalog panicked: %v", failure)
		}
	}()
	s := commandpalette.State{Open: true}
	chosen := ""
	tt := ui.NewTester(func(c *ui.Context) {
		commandpalette.Palette(c, &s, []commandpalette.Item{
			{Label: "Missing ID"},
			{ID: "a", Label: "Alpha", Disabled: true},
			{ID: "a", Label: "Conflicting Alpha"},
			{ID: "b", Label: "Beta"},
		}, commandpalette.Options{Title: "Commands", OnChoose: func(id string) { chosen = id }})
	}, 600, 450)
	if tt.HasText("Missing ID") || tt.HasText("Conflicting Alpha") {
		t.Fatalf("invalid results remained available: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if chosen != "b" || s.Open {
		t.Fatalf("invalid item shadowed the available command: chosen=%q open=%t", chosen, s.Open)
	}
}
