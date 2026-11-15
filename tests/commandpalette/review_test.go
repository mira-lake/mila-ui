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
